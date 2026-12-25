package payments

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/currency"
	"pressdesk/internal/admin"
)

type Service struct{ admin.Service }

var OrderIneligible = errors.New("PAYMENT_ORDER_INELIGIBLE")
var ExceedsBalance = errors.New("PAYMENT_EXCEEDS_BALANCE")
var ExceedsAvailable = errors.New("PAYMENT_EXCEEDS_AVAILABLE")
var TargetExceeded = errors.New("PAYMENT_TARGET_EXCEEDED")
var ReleaseExceeded = errors.New("PAYMENT_RELEASE_EXCEEDED")
var ReversalUnavailable = errors.New("PAYMENT_REVERSAL_UNAVAILABLE")

type Receipt struct {
	RequestID string `json:"requestId"`
	OrderID   string `json:"orderId"`
	Currency  string `json:"currency"`
	Amount    string `json:"amount"`
	Method    string `json:"method"`
}
type Command struct {
	RequestID string `json:"requestId"`
	Kind      string `json:"kind"`
	Amount    string `json:"amount"`
	Target    string `json:"target"`
	TargetID  string `json:"targetId"`
	Reason    string `json:"reason"`
}
type Event struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Amount      string    `json:"amount"`
	Target      string    `json:"target"`
	TargetID    string    `json:"targetId"`
	TargetLabel string    `json:"targetLabel"`
	Reason      string    `json:"reason"`
	Actor       string    `json:"actor"`
	Created     time.Time `json:"created"`
}
type Payment struct {
	ID          string    `json:"id"`
	OrderID     string    `json:"orderId"`
	OrderNumber string    `json:"orderNumber"`
	CustomerID  string    `json:"customerId"`
	Customer    string    `json:"customer"`
	Currency    string    `json:"currency"`
	Scale       int       `json:"scale"`
	Amount      string    `json:"amount"`
	Refunded    string    `json:"refunded"`
	Allocated   string    `json:"allocated"`
	Available   string    `json:"available"`
	Method      string    `json:"method"`
	Created     time.Time `json:"created"`
	Events      []Event   `json:"events"`
}
type Balance struct {
	Currency    string `json:"currency"`
	Scale       int    `json:"scale"`
	Total       string `json:"total"`
	Received    string `json:"received"`
	Allocated   string `json:"allocated"`
	Outstanding string `json:"outstanding"`
}
type Page struct {
	Items      []Payment `json:"items"`
	NextCursor string    `json:"nextCursor"`
}

var amountPattern = regexp.MustCompile(`^[0-9]{1,19}(\.[0-9]{1,6})?$`)
var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)

func validCurrency(code string) bool {
	if !currencyPattern.MatchString(code) || code == "XXX" {
		return false
	}
	unit, err := currency.ParseISO(code)
	return err == nil && unit.String() == code
}

func parseAmount(value string, scale int) (int64, error) {
	if scale < 0 || scale > 6 || !amountPattern.MatchString(value) {
		return 0, admin.Invalid
	}
	whole, fraction, _ := strings.Cut(value, ".")
	if len(fraction) > scale {
		return 0, admin.Invalid
	}
	n, err := strconv.ParseInt(whole+fraction+strings.Repeat("0", scale-len(fraction)), 10, 64)
	if err != nil || n <= 0 {
		return 0, admin.Invalid
	}
	return n, nil
}
func dbError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return admin.Missing
	}
	return err
}
func (s Service) read(ctx context.Context, q admin.Request) error {
	m, err := s.Me(ctx, q)
	if err != nil {
		return err
	}
	if !m.Can("payments.read") && !m.Can("payments.manage") {
		return admin.Denied
	}
	return nil
}

// Commands share a request namespace. The same actor may safely retry an identical command.
func replay(ctx context.Context, tx *sql.Tx, request, actor string, payload []byte) (string, error) {
	var id string
	var same bool
	err := tx.QueryRowContext(ctx, `SELECT payment_id,actor=$2::uuid AND payload=$3::jsonb FROM pressdesk.payment_commands WHERE request_id=$1`, request, actor, string(payload)).Scan(&id, &same)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if !same {
		return "", admin.Conflict
	}
	return id, nil
}
func remember(ctx context.Context, tx *sql.Tx, request, actor, id string, payload []byte) error {
	_, err := tx.ExecContext(ctx, "INSERT INTO pressdesk.payment_commands(request_id,actor,payload,payment_id) VALUES($1,$2,$3::jsonb,$4)", request, actor, string(payload), id)
	return err
}
func orderTotal(ctx context.Context, tx *sql.Tx, order, currency string) (int64, int, error) {
	var total string
	var scale int
	err := tx.QueryRowContext(ctx, `SELECT sum(i.amount)::text,min(i.scale) FROM pressdesk.ad_issues i JOIN pressdesk.ads a ON a.id=i.ad_id WHERE a.order_id=$1 AND i.currency=$2 AND i.status NOT IN('cancelled','moved') GROUP BY i.currency HAVING min(i.scale)=max(i.scale)`, order, currency).Scan(&total, &scale)
	if err != nil {
		return 0, 0, dbError(err)
	}
	n, err := strconv.ParseInt(total, 10, 64)
	if err != nil {
		return 0, 0, admin.Invalid
	}
	return n, scale, nil
}
func netReceived(ctx context.Context, tx *sql.Tx, order, currency string) (int64, error) {
	var value string
	err := tx.QueryRowContext(ctx, `SELECT coalesce(sum(p.amount-coalesce((SELECT sum(e.amount) FROM pressdesk.payment_events e WHERE e.payment_id=p.id AND e.kind IN('refund','reverse')),0)),0)::text FROM pressdesk.payments p WHERE p.order_id=$1 AND p.currency=$2`, order, currency).Scan(&value)
	if err != nil {
		return 0, err
	}
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, admin.Invalid
	}
	return n, nil
}
func (s Service) Receive(ctx context.Context, q admin.Request, in Receipt) (Payment, error) {
	var result Payment
	if !admin.ValidID(in.RequestID) || !admin.ValidID(in.OrderID) || (in.Method != "cash" && in.Method != "card" && in.Method != "bank") || !validCurrency(in.Currency) {
		return result, admin.Invalid
	}
	payload, _ := json.Marshal(struct {
		Kind string
		Receipt
	}{"receive", in})
	err := s.Write(ctx, q, "payments.manage", func(tx *sql.Tx, actor string) error {
		id, err := replay(ctx, tx, in.RequestID, actor, payload)
		if err != nil {
			return err
		}
		if id != "" {
			result, err = detail(ctx, tx, id)
			return err
		}
		var status string
		if err = tx.QueryRowContext(ctx, "SELECT status FROM pressdesk.orders WHERE id=$1 FOR UPDATE", in.OrderID).Scan(&status); err != nil {
			return dbError(err)
		}
		if status == "draft" || status == "cancelled" {
			return OrderIneligible
		}
		total, scale, err := orderTotal(ctx, tx, in.OrderID, in.Currency)
		if errors.Is(err, admin.Missing) {
			// No active placements in this currency means zero outstanding total.
			return ExceedsBalance
		}
		if err != nil {
			return err
		}
		n, err := parseAmount(in.Amount, scale)
		if err != nil {
			return err
		}
		received, err := netReceived(ctx, tx, in.OrderID, in.Currency)
		if err != nil {
			return err
		}
		if n > total-received {
			return ExceedsBalance
		}
		if err = tx.QueryRowContext(ctx, `INSERT INTO pressdesk.payments(order_id,request_id,actor,amount,currency,scale,method) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id`, in.OrderID, in.RequestID, actor, n, in.Currency, scale, in.Method).Scan(&id); err != nil {
			return err
		}
		if err = remember(ctx, tx, in.RequestID, actor, id, payload); err != nil {
			return err
		}
		if err = admin.Audit(ctx, tx, q, actor, "payments.receive", id, nil, map[string]any{"orderId": in.OrderID, "currency": in.Currency, "amount": strconv.FormatInt(n, 10), "method": in.Method}); err != nil {
			return err
		}
		result, err = detail(ctx, tx, id)
		return err
	})
	return result, err
}
func (s Service) Apply(ctx context.Context, q admin.Request, id string, in Command) (Payment, error) {
	var result Payment
	if !admin.ValidID(id) || !admin.ValidID(in.RequestID) || len([]rune(in.Reason)) > 500 {
		return result, admin.Invalid
	}
	in.Reason = strings.TrimSpace(in.Reason)
	if in.Kind != "allocate" && in.Kind != "release" && in.Kind != "refund" && in.Kind != "reverse" {
		return result, admin.Invalid
	}
	if in.Kind == "allocate" && ((in.Target != "order" && in.Target != "ad" && in.Target != "appearance") || !admin.ValidID(in.TargetID)) {
		return result, admin.Invalid
	}
	if in.Kind == "release" && (in.Target != "" || !admin.ValidID(in.TargetID) || in.Reason == "") {
		return result, admin.Invalid
	}
	if (in.Kind == "refund" || in.Kind == "reverse") && (in.Target != "" || in.TargetID != "" || in.Reason == "") {
		return result, admin.Invalid
	}
	payload, _ := json.Marshal(struct {
		PaymentID string
		Command
	}{id, in})
	err := s.Write(ctx, q, "payments.manage", func(tx *sql.Tx, actor string) error {
		previous, err := replay(ctx, tx, in.RequestID, actor, payload)
		if err != nil {
			return err
		}
		if previous != "" {
			result, err = detail(ctx, tx, previous)
			return err
		}
		p, err := detail(ctx, tx, id)
		if err != nil {
			return err
		}
		n, err := parseAmount(in.Amount, p.Scale)
		if err != nil {
			return err
		}
		available, _ := strconv.ParseInt(p.Available, 10, 64)
		refunded, _ := strconv.ParseInt(p.Refunded, 10, 64)
		allocated, _ := strconv.ParseInt(p.Allocated, 10, 64)
		original, _ := strconv.ParseInt(p.Amount, 10, 64)
		switch in.Kind {
		case "allocate":
			if n > available {
				return ExceedsAvailable
			}
			if err = checkTarget(ctx, tx, p, in.Target, in.TargetID, n); err != nil {
				return err
			}
		case "release":
			var remaining string
			err = tx.QueryRowContext(ctx, `SELECT (a.amount-coalesce((SELECT sum(r.amount) FROM pressdesk.payment_events r WHERE r.payment_id=a.payment_id AND r.kind='release' AND r.target_id=a.id),0))::text FROM pressdesk.payment_events a WHERE a.id=$1 AND a.payment_id=$2 AND a.kind='allocate'`, in.TargetID, id).Scan(&remaining)
			if err != nil {
				return dbError(err)
			}
			r, err := strconv.ParseInt(remaining, 10, 64)
			if err != nil || n > r {
				return ReleaseExceeded
			}
		case "refund":
			if n > available {
				return ExceedsAvailable
			}
		case "reverse":
			if n != original || refunded != 0 || allocated != 0 {
				return ReversalUnavailable
			}
		}
		var targetID any
		if in.TargetID != "" {
			targetID = in.TargetID
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO pressdesk.payment_events(payment_id,request_id,actor,kind,amount,target,target_id,reason) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, id, in.RequestID, actor, in.Kind, n, in.Target, targetID, in.Reason); err != nil {
			return err
		}
		if err = remember(ctx, tx, in.RequestID, actor, id, payload); err != nil {
			return err
		}
		if err = admin.Audit(ctx, tx, q, actor, "payments."+in.Kind, id, nil, map[string]any{"amount": strconv.FormatInt(n, 10), "target": in.Target, "targetId": in.TargetID, "reason": in.Reason}); err != nil {
			return err
		}
		result, err = detail(ctx, tx, id)
		return err
	})
	return result, err
}
