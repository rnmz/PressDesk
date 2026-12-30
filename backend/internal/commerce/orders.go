package commerce

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/text/currency"
	"pressdesk/internal/admin"
	"pressdesk/internal/layouts"
	"pressdesk/internal/media"
	"slices"
	"strconv"
	"strings"
)

var OrderRequestChanged = errors.New("ORDER_REQUEST_CHANGED")
var TariffMissing = errors.New("TARIFF_MISSING")
var BlockUnavailable = errors.New("BLOCK_UNAVAILABLE")
var FrameMissing = errors.New("FRAME_MISSING")
var IntakeClosed = errors.New("INTAKE_CLOSED")
var OrderUnconfirmed = errors.New("ORDER_UNCONFIRMED")
var OrderUnfinished = errors.New("ORDER_UNFINISHED")
var OrderHasPayments = errors.New("ORDER_HAS_PAYMENTS")
var OrderHasPublished = errors.New("ORDER_HAS_PUBLISHED")
var PlacementIssueLocked = errors.New("PLACEMENT_ISSUE_LOCKED")

type AdInput struct {
	ID            string   `json:"adId"`
	Kind          string   `json:"kind"`
	Headline      string   `json:"headline"`
	Body          string   `json:"body"`
	Contacts      string   `json:"contacts"`
	Category      string   `json:"category"`
	FreeReason    string   `json:"freeReason"`
	Notes         string   `json:"notes"`
	PublicationID string   `json:"publicationId"`
	BlockID       string   `json:"blockId"`
	Issues        []string `json:"issues"`
}
type OrderInput struct {
	RequestID  string    `json:"requestId,omitempty"`
	Version    int       `json:"version"`
	CustomerID string    `json:"customerId"`
	Notes      string    `json:"notes"`
	Ads        []AdInput `json:"ads"`
}
type OrderTransition struct {
	Version int    `json:"version"`
	Status  string `json:"status"`
	Reason  string `json:"reason"`
}
type AppearanceTransition struct {
	Version int    `json:"version"`
	Status  string `json:"status"`
	Reason  string `json:"reason"`
}
type Orders struct{ admin.Service }

// orderAuditSnapshot retains commercial history without copying contact details
// or free-text content into the audit log.
func orderAuditSnapshot(ctx context.Context, tx *sql.Tx, id string) (json.RawMessage, error) {
	return jsonRow(ctx, tx, `SELECT jsonb_build_object(
		'id',o.id,'number',o.number,'version',o.version,'status',o.status,'customerId',o.customer_id,
		'ads',coalesce((SELECT jsonb_agg(jsonb_build_object(
			'adId',a.id,'kind',a.kind,'publicationId',a.publication_id,'blockId',a.block_id,
			'issues',coalesce((SELECT jsonb_agg(jsonb_build_object(
				'id',i.id,'appearanceId',ai.id,'status',ai.status,'amount',ai.amount::text,
				'currency',ai.currency,'scale',ai.scale,'tariffRevision',ai.tariff_revision,
				'tariffEffective',ai.tariff_effective
			)) FROM pressdesk.ad_issues ai JOIN pressdesk.issues i ON i.id=ai.issue_id
			WHERE ai.ad_id=a.id),'[]')
		)) FROM pressdesk.ads a WHERE a.order_id=o.id),'[]')
	) FROM pressdesk.orders o WHERE o.id=$1`, id)
}

type Attachment struct {
	ID          string `json:"id"`
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	SHA256      string `json:"sha256"`
	Created     string `json:"created"`
	DownloadURL string `json:"downloadUrl"`
}
type AttachmentFile struct {
	Attachment
	Key string
}
type priceSnapshot struct {
	kind, publication, block, code, name, currency string
	width, height, scale, revision                 int
	minor                                          int64
	tariffID, effective                            sql.NullString
}

func (s Orders) CanAttach(ctx context.Context, q admin.Request, orderID, adID string) error {
	m, e := s.Me(ctx, q)
	if e != nil {
		return e
	}
	if !m.Can("orders.manage") {
		return admin.Denied
	}
	if !admin.ValidID(orderID) || !admin.ValidID(adID) {
		return admin.Invalid
	}
	var status string
	e = s.DB.QueryRowContext(ctx, "SELECT o.status FROM pressdesk.orders o JOIN pressdesk.ads a ON a.order_id=o.id WHERE o.id=$1 AND a.id=$2", orderID, adID).Scan(&status)
	if e != nil {
		return mapped(e)
	}
	if status != "draft" {
		return admin.Conflict
	}
	return nil
}

func (s Orders) AddAttachment(ctx context.Context, q admin.Request, orderID, adID string, file media.File) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.Write(ctx, q, "orders.manage", func(tx *sql.Tx, actor string) error {
		if !admin.ValidID(orderID) || !admin.ValidID(adID) || file.Key == "" || file.Size < 1 || file.Size > media.MaxBytes {
			return admin.Invalid
		}
		var status string
		err := tx.QueryRowContext(ctx, "SELECT o.status FROM pressdesk.orders o JOIN pressdesk.ads a ON a.order_id=o.id WHERE o.id=$1 AND a.id=$2 FOR UPDATE OF o", orderID, adID).Scan(&status)
		if err != nil {
			return mapped(err)
		}
		if status != "draft" {
			return admin.Conflict
		}
		var id string
		err = tx.QueryRowContext(ctx, `INSERT INTO pressdesk.ad_attachments(ad_id,actor,storage_key,file_name,content_type,size,sha256) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id`, adID, actor, file.Key, file.Name, file.MIME, file.Size, file.SHA256).Scan(&id)
		if err != nil {
			return err
		}
		out, err = jsonRow(ctx, tx, `SELECT jsonb_build_object('id',id,'fileName',file_name,'contentType',content_type,'size',size,'sha256',sha256,'created',created,'downloadUrl',format('/api/v1/orders/%s/ads/%s/attachments/%s/file',$2::text,$3::text,id::text)) FROM pressdesk.ad_attachments WHERE id=$1`, id, orderID, adID)
		if err != nil {
			return err
		}
		return admin.Audit(ctx, tx, q, actor, "orders.attachment.add", id, nil, map[string]any{"orderId": orderID, "adId": adID, "fileName": file.Name, "contentType": file.MIME, "size": file.Size, "sha256": file.SHA256})
	})
	return out, err
}
func (s Orders) Attachments(ctx context.Context, q admin.Request, orderID, adID string) (json.RawMessage, error) {
	if e := s.read(ctx, q); e != nil {
		return nil, e
	}
	if !admin.ValidID(orderID) || !admin.ValidID(adID) {
		return nil, admin.Invalid
	}
	var out json.RawMessage
	e := s.DB.QueryRowContext(ctx, `SELECT coalesce(jsonb_agg(jsonb_build_object('id',f.id,'fileName',f.file_name,'contentType',f.content_type,'size',f.size,'sha256',f.sha256,'created',f.created,'downloadUrl','/api/v1/orders/'||$1::text||'/ads/'||$2::text||'/attachments/'||f.id::text||'/file') ORDER BY f.created,f.id),'[]') FROM pressdesk.ad_attachments f JOIN pressdesk.ads a ON a.id=f.ad_id WHERE a.id=$2::uuid AND a.order_id=$1::uuid`, orderID, adID).Scan(&out)
	if e != nil {
		return nil, e
	}
	var exists bool
	if e = s.DB.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pressdesk.ads WHERE id=$1 AND order_id=$2)", adID, orderID).Scan(&exists); e != nil {
		return nil, e
	}
	if !exists {
		return nil, admin.Missing
	}
	return out, nil
}
func (s Orders) Attachment(ctx context.Context, q admin.Request, orderID, adID, attachmentID string) (AttachmentFile, error) {
	if e := s.read(ctx, q); e != nil {
		return AttachmentFile{}, e
	}
	if !admin.ValidID(orderID) || !admin.ValidID(adID) || !admin.ValidID(attachmentID) {
		return AttachmentFile{}, admin.Invalid
	}
	var f AttachmentFile
	e := s.DB.QueryRowContext(ctx, `SELECT x.id,x.file_name,x.content_type,x.size,x.sha256,x.created,x.storage_key FROM pressdesk.ad_attachments x JOIN pressdesk.ads a ON a.id=x.ad_id WHERE x.id=$1 AND a.id=$2 AND a.order_id=$3`, attachmentID, adID, orderID).Scan(&f.ID, &f.FileName, &f.ContentType, &f.Size, &f.SHA256, &f.Created, &f.Key)
	if e != nil {
		return AttachmentFile{}, mapped(e)
	}
	f.DownloadURL = "/api/v1/orders/" + orderID + "/ads/" + adID + "/attachments/" + attachmentID + "/file"
	return f, nil
}

func (s Orders) Transition(ctx context.Context, q admin.Request, id string, in OrderTransition) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.Write(ctx, q, "orders.manage", func(tx *sql.Tx, actor string) error {
		if !admin.ValidID(id) || in.Version < 1 || in.Status == "" || !size(strings.TrimSpace(in.Reason), 500) {
			return admin.Invalid
		}
		var current string
		var version int
		err := tx.QueryRowContext(ctx, "SELECT status,version FROM pressdesk.orders WHERE id=$1 FOR UPDATE", id).Scan(&current, &version)
		if err != nil {
			return mapped(err)
		}
		if version != in.Version {
			return admin.Conflict
		}
		allowed := nextStages(current)
		if !slices.Contains(allowed, in.Status) {
			return admin.Conflict
		}
		if in.Status == "cancelled" && strings.TrimSpace(in.Reason) == "" {
			return admin.Invalid
		}
		if in.Status == "awaiting_confirmation" || in.Status == "confirmed" || in.Status == "completed" {
			var total, open, published int
			err = tx.QueryRowContext(ctx, `WITH bookings AS MATERIALIZED (
 SELECT i.status,i.intake,ai.status AS appearance,p.active FROM pressdesk.ads a
 JOIN pressdesk.ad_issues ai ON ai.ad_id=a.id JOIN pressdesk.issues i ON i.id=ai.issue_id
 JOIN pressdesk.publications p ON p.id=i.publication_id
 WHERE a.order_id=$1 AND ai.status NOT IN ('cancelled','moved') ORDER BY i.id FOR SHARE OF i,p)
 SELECT count(*), count(*) FILTER(WHERE active AND status='accepting_ads' AND intake>clock_timestamp()),
 count(*) FILTER(WHERE appearance='published') FROM bookings`, id).Scan(&total, &open, &published)
			if err != nil {
				return err
			}
			if total == 0 || in.Status == "completed" && published != total {
				return OrderUnfinished
			}
			if in.Status != "completed" && open != total {
				return IntakeClosed
			}
		}
		if in.Status == "cancelled" {
			var funds bool
			if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pressdesk.payments p WHERE p.order_id=$1 AND p.amount>coalesce((SELECT sum(e.amount) FROM pressdesk.payment_events e WHERE e.payment_id=p.id AND e.kind IN('refund','reverse')),0))`, id).Scan(&funds); err != nil {
				return err
			}
			if funds {
				return OrderHasPayments
			}
			var published bool
			if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pressdesk.ad_issues ai JOIN pressdesk.ads a ON a.id=ai.ad_id WHERE a.order_id=$1 AND ai.status='published')", id).Scan(&published); err != nil {
				return err
			}
			if published {
				return OrderHasPublished
			}
			var locked bool
			if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pressdesk.ad_issues ai
			 JOIN pressdesk.ads a ON a.id=ai.ad_id JOIN pressdesk.issues i ON i.id=ai.issue_id
			 WHERE a.order_id=$1 AND ai.status NOT IN ('cancelled','moved')
			 AND i.status IN ('approved_for_print','exported','published','archived'))`, id).Scan(&locked); err != nil {
				return err
			}
			if locked {
				return PlacementIssueLocked
			}
		}
		if in.Status != "cancelled" && strings.TrimSpace(in.Reason) != "" {
			return admin.Invalid
		}
		before, err := orderAuditSnapshot(ctx, tx, id)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE pressdesk.orders SET status=$1,version=version+1 WHERE id=$2", in.Status, id); err != nil {
			return err
		}
		if in.Status == "cancelled" {
			rows, e := tx.QueryContext(ctx, `SELECT ai.id,ai.status FROM pressdesk.ad_issues ai JOIN pressdesk.ads a ON a.id=ai.ad_id WHERE a.order_id=$1 AND ai.status NOT IN('cancelled','moved') FOR UPDATE OF ai`, id)
			if e != nil {
				return e
			}
			type appearance struct{ id, status string }
			var items []appearance
			for rows.Next() {
				var item appearance
				if e = rows.Scan(&item.id, &item.status); e != nil {
					rows.Close()
					return e
				}
				items = append(items, item)
			}
			e = rows.Err()
			rows.Close()
			if e != nil {
				return e
			}
			for _, item := range items {
				if _, e = tx.ExecContext(ctx, "UPDATE pressdesk.ad_issues SET status='cancelled',version=version+1 WHERE id=$1", item.id); e != nil {
					return e
				}
				if _, e = tx.ExecContext(ctx, "INSERT INTO pressdesk.ad_issue_history(appearance_id,actor,previous,next,reason) VALUES($1,$2,$3,'cancelled',$4)", item.id, actor, item.status, strings.TrimSpace(in.Reason)); e != nil {
					return e
				}
			}
			if err = layouts.ReleaseCancelled(ctx, tx, q, actor, id, ""); err != nil {
				return err
			}
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO pressdesk.order_status_history(order_id,actor,previous,next,reason) VALUES($1,$2,$3,$4,$5)", id, actor, current, in.Status, strings.TrimSpace(in.Reason)); err != nil {
			return err
		}
		out, err = jsonRow(ctx, tx, "SELECT to_jsonb(o) FROM pressdesk.order_cards o WHERE id=$1", id)
		if err != nil {
			return err
		}
		return admin.Audit(ctx, tx, q, actor, "orders.status", id, before, map[string]string{"status": in.Status, "reason": strings.TrimSpace(in.Reason)})
	})
	return out, err
}

func jsonRow(ctx context.Context, tx *sql.Tx, query string, args ...any) (json.RawMessage, error) {
	var b json.RawMessage
	e := tx.QueryRowContext(ctx, query, args...).Scan(&b)
	return b, mapped(e)
}
func (s Orders) read(ctx context.Context, q admin.Request) error {
	m, e := s.Me(ctx, q)
	if e != nil {
		return e
	}
	if m.Can("orders.read") || m.Can("orders.manage") {
		return nil
	}
	return admin.Denied
}
func unique(values []string) bool {
	seen := map[string]bool{}
	for _, v := range values {
		if seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

type publicationMeta struct {
	zone, prefix, currency string
	pages                  int
	active                 bool
}

func (s Orders) List(ctx context.Context, q admin.Request, search, cursor, customer, status, issue string) (admin.Page, error) {
	if e := s.read(ctx, q); e != nil {
		return admin.Page{}, e
	}
	if issue != "" && !admin.ValidID(issue) || !size(search, 200) || cursor != "" && !admin.ValidID(cursor) || customer != "" && !admin.ValidID(customer) {
		return admin.Page{}, admin.Invalid
	}
	if status != "" && !slices.Contains([]string{"draft", "awaiting_confirmation", "confirmed", "in_progress", "completed", "cancelled"}, status) {
		return admin.Page{}, admin.Invalid
	}
	return page(s.DB.QueryContext(ctx, `SELECT o.id,to_jsonb(o) FROM pressdesk.order_cards o
 WHERE ($1='' OR strpos(lower(o.customer||' '||o.number),lower($1))>0)
 AND ($2='' OR (o.created,o.id)<(SELECT created,id FROM pressdesk.orders WHERE id=nullif($2,'')::uuid))
	 AND ($3='' OR o."customerId"=nullif($3,'')::uuid) AND ($4='' OR o.status=$4)
 AND ($5='' OR EXISTS(SELECT 1 FROM pressdesk.ads a JOIN pressdesk.ad_issues ai ON ai.ad_id=a.id WHERE a.order_id=o.id AND ai.issue_id=nullif($5,'')::uuid))
 ORDER BY o.created DESC,o.id DESC LIMIT 31`, search, cursor, customer, status, issue))
}
func (s Orders) Detail(ctx context.Context, q admin.Request, id string) (json.RawMessage, error) {
	if e := s.read(ctx, q); e != nil {
		return nil, e
	}
	if !admin.ValidID(id) {
		return nil, admin.Invalid
	}
	tx, e := s.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if e != nil {
		return nil, e
	}
	defer tx.Rollback()
	raw, e := jsonRow(ctx, tx, "SELECT to_jsonb(o) FROM pressdesk.order_cards o WHERE id=$1", id)
	if e != nil {
		return nil, e
	}
	var status string
	if e = tx.QueryRowContext(ctx, "SELECT status FROM pressdesk.orders WHERE id=$1", id).Scan(&status); e != nil {
		return nil, mapped(e)
	}
	files, e := jsonRow(ctx, tx, `SELECT coalesce(jsonb_object_agg(ad_id,attachments),'{}') FROM (
 SELECT a.id ad_id,jsonb_agg(jsonb_build_object('id',f.id,'fileName',f.file_name,'contentType',f.content_type,
 'size',f.size,'sha256',f.sha256,'created',f.created,'downloadUrl','/api/v1/orders/'||a.order_id||'/ads/'||a.id||'/attachments/'||f.id||'/file')
 ORDER BY f.created,f.id) attachments
 FROM pressdesk.ads a JOIN pressdesk.ad_attachments f ON f.ad_id=a.id WHERE a.order_id=$1 GROUP BY a.id
 ) grouped`, id)
	if e != nil {
		return nil, e
	}
	next := nextStages(status)
	if status == "confirmed" || status == "in_progress" {
		var ready bool
		if e = tx.QueryRowContext(ctx, `SELECT coalesce(bool_and(ai.status='published'),false)
 FROM pressdesk.ads a JOIN pressdesk.ad_issues ai ON ai.ad_id=a.id
 WHERE a.order_id=$1 AND ai.status NOT IN ('cancelled','moved')`, id).Scan(&ready); e != nil {
			return nil, e
		}
		if ready {
			next = []string{"completed"}
		} else {
			next = slices.DeleteFunc(next, func(s string) bool { return s == "completed" })
		}
	}
	result, e := json.Marshal(map[string]any{"order": raw, "next": next, "attachments": files})
	if e != nil {
		return nil, e
	}
	return result, tx.Commit()
}
func nextStages(status string) []string {
	switch status {
	case "draft":
		return []string{"awaiting_confirmation", "cancelled"}
	case "awaiting_confirmation":
		return []string{"confirmed", "cancelled"}
	case "confirmed":
		return []string{"in_progress", "completed", "cancelled"}
	case "in_progress":
		return []string{"completed", "cancelled"}
	default:
		return []string{}
	}
}
func nextAppearance(status string) []string {
	switch status {
	case "planned":
		return []string{"prepared", "cancelled"}
	case "prepared":
		return []string{"placed", "cancelled"}
	case "placed":
		return []string{"proofed", "cancelled"}
	case "proofed":
		return []string{"published", "cancelled"}
	default:
		return []string{}
	}
}
func (s Orders) Appearance(ctx context.Context, q admin.Request, orderID, appearanceID string, in AppearanceTransition) (json.RawMessage, error) {
	var out json.RawMessage
	err := s.Write(ctx, q, "orders.manage", func(tx *sql.Tx, actor string) error {
		if !admin.ValidID(orderID) || !admin.ValidID(appearanceID) || in.Version < 1 || !size(strings.TrimSpace(in.Reason), 500) {
			return admin.Invalid
		}
		var current, orderStatus, issueStatus string
		var issuePublished bool
		var version int
		err := tx.QueryRowContext(ctx, `SELECT ai.status,ai.version,(i.status='published' OR EXISTS(SELECT 1 FROM pressdesk.issue_history h WHERE h.issue_id=i.id AND h.status='published')),o.status,i.status FROM pressdesk.ad_issues ai JOIN pressdesk.ads a ON a.id=ai.ad_id JOIN pressdesk.issues i ON i.id=ai.issue_id JOIN pressdesk.orders o ON o.id=a.order_id WHERE a.order_id=$1 AND ai.id=$2 FOR UPDATE OF ai`, orderID, appearanceID).Scan(&current, &version, &issuePublished, &orderStatus, &issueStatus)
		if err != nil {
			return mapped(err)
		}
		if in.Status != "cancelled" && (orderStatus == "draft" || orderStatus == "awaiting_confirmation") {
			return OrderUnconfirmed
		}
		if orderStatus == "draft" || orderStatus == "cancelled" {
			return admin.Conflict
		}
		if version != in.Version {
			return admin.Conflict
		}
		allowed := nextAppearance(current)
		if !slices.Contains(allowed, in.Status) {
			return admin.Conflict
		}
		if in.Status == "cancelled" && strings.TrimSpace(in.Reason) == "" || in.Status != "cancelled" && strings.TrimSpace(in.Reason) != "" {
			return admin.Invalid
		}
		if in.Status == "placed" || in.Status == "proofed" {
			var present bool
			if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pressdesk.ad_issues ai
 JOIN LATERAL (SELECT document FROM pressdesk.layouts WHERE issue_id=ai.issue_id ORDER BY version DESC LIMIT 1) l ON true
 CROSS JOIN LATERAL jsonb_array_elements(l.document->'pages') p
 CROSS JOIN LATERAL jsonb_array_elements(p->'elements') el
 WHERE ai.id=$1 AND el->>'kind'='ad' AND el->>'appearanceId'=ai.id::text
 AND (el->>'width')::int=ai.width AND (el->>'height')::int=ai.height)`, appearanceID).Scan(&present); err != nil {
				return err
			}
			if !present {
				return FrameMissing
			}
		}
		if in.Status == "published" && !issuePublished {
			return admin.Conflict
		}
		if in.Status == "cancelled" {
			if issueStatus == "approved_for_print" || issueStatus == "exported" || issueStatus == "published" || issueStatus == "archived" {
				return PlacementIssueLocked
			}
			var funds bool
			if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pressdesk.payments p WHERE p.order_id=$1 AND p.amount>coalesce((SELECT sum(e.amount) FROM pressdesk.payment_events e WHERE e.payment_id=p.id AND e.kind IN('refund','reverse')),0))`, orderID).Scan(&funds); err != nil {
				return err
			}
			if funds {
				return OrderHasPayments
			}
		}
		if _, err = tx.ExecContext(ctx, "UPDATE pressdesk.ad_issues SET status=$1,version=version+1 WHERE id=$2", in.Status, appearanceID); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO pressdesk.ad_issue_history(appearance_id,actor,previous,next,reason) VALUES($1,$2,$3,$4,$5)", appearanceID, actor, current, in.Status, strings.TrimSpace(in.Reason)); err != nil {
			return err
		}
		if in.Status == "cancelled" {
			if err = layouts.ReleaseCancelled(ctx, tx, q, actor, orderID, appearanceID); err != nil {
				return err
			}
		}
		out, err = jsonRow(ctx, tx, "SELECT jsonb_build_object('id',ai.id,'status',ai.status,'version',ai.version,'reason',coalesce((SELECT reason FROM pressdesk.ad_issue_history WHERE appearance_id=ai.id ORDER BY created DESC,id DESC LIMIT 1),''),'history',(SELECT coalesce(jsonb_agg(jsonb_build_object('previous',h.previous,'next',h.next,'reason',h.reason,'actor',u.name,'created',h.created) ORDER BY h.created,h.id),'[]') FROM pressdesk.ad_issue_history h JOIN pressdesk.users u ON u.id=h.actor WHERE h.appearance_id=ai.id)) FROM pressdesk.ad_issues ai WHERE ai.id=$1", appearanceID)
		if err != nil {
			return err
		}
		return admin.Audit(ctx, tx, q, actor, "orders.appearance.status", appearanceID, map[string]string{"status": current}, map[string]string{"status": in.Status, "reason": strings.TrimSpace(in.Reason)})
	})
	return out, err
}
func validAd(a AdInput) bool {
	for _, issue := range a.Issues {
		if !admin.ValidID(issue) {
			return false
		}
	}
	return (a.ID == "" || admin.ValidID(a.ID)) && (a.Kind == "paid" || a.Kind == "free") && size(strings.TrimSpace(a.Headline), 160) && strings.TrimSpace(a.Headline) != "" && size(a.Body, 8000) && size(a.Contacts, 1000) && size(a.Category, 80) && size(a.Notes, 3000) && size(a.FreeReason, 500) && admin.ValidID(a.PublicationID) && admin.ValidID(a.BlockID) && len(a.Issues) > 0 && len(a.Issues) <= 100 && a.Issues != nil && unique(a.Issues) && (a.Kind != "free" || strings.TrimSpace(a.FreeReason) != "")
}
func (s Orders) Save(ctx context.Context, q admin.Request, id string, in OrderInput) (json.RawMessage, error) {
	var out json.RawMessage
	e := s.Write(ctx, q, "orders.manage", func(tx *sql.Tx, actor string) error {
		var e error
		if id != "" && !admin.ValidID(id) || !admin.ValidID(in.CustomerID) || len(in.Ads) < 1 || len(in.Ads) > 50 || !size(in.Notes, 4000) {
			return admin.Invalid
		}
		var digest [sha256.Size]byte
		if in.RequestID != "" {
			if id != "" || !admin.ValidID(in.RequestID) {
				return admin.Invalid
			}
			payload, err := json.Marshal(in)
			if err != nil {
				return err
			}
			digest = sha256.Sum256(payload)
			var matches bool
			err = tx.QueryRowContext(ctx, `SELECT r.digest=$2 AND o.actor=$3 AND o.version=1 AND o.status='draft',
 to_jsonb(c)||jsonb_build_object('inputAdIds',r.ad_ids)
 FROM pressdesk.order_requests r JOIN pressdesk.orders o ON o.id=r.order_id
 JOIN pressdesk.order_cards c ON c.id=o.id WHERE r.request_id=$1`, in.RequestID, digest[:], actor).Scan(&matches, &out)
			if err == nil {
				if !matches {
					return OrderRequestChanged
				}
				return nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		var action = "orders.create"
		var before json.RawMessage
		existingAds := map[string]bool{}
		incomingAds := map[string]bool{}
		snapshots := map[string]priceSnapshot{}
		var customerOK bool
		if e := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pressdesk.customers WHERE id=$1 AND active FOR SHARE)", in.CustomerID).Scan(&customerOK); e != nil {
			return e
		}
		if !customerOK {
			return admin.Missing
		}
		if id != "" {
			var version int
			var status string
			e := tx.QueryRowContext(ctx, "SELECT version,status FROM pressdesk.orders WHERE id=$1 AND customer_id=$2 FOR UPDATE", id, in.CustomerID).Scan(&version, &status)
			if e != nil {
				return mapped(e)
			}
			if version != in.Version || status != "draft" {
				return admin.Conflict
			}
			before, e = orderAuditSnapshot(ctx, tx, id)
			if e != nil {
				return e
			}
			action = "orders.update"
			prices, err := tx.QueryContext(ctx, `SELECT ai.ad_id,ai.issue_id,a.kind,a.publication_id,a.block_id,ai.block_code,ai.block_name,ai.width,ai.height,ai.currency,ai.scale,ai.amount,ai.tariff_id::text,ai.tariff_effective::text,ai.tariff_revision FROM pressdesk.ad_issues ai JOIN pressdesk.ads a ON a.id=ai.ad_id WHERE a.order_id=$1`, id)
			if err != nil {
				return err
			}
			for prices.Next() {
				var ad, issue string
				var p priceSnapshot
				if err = prices.Scan(&ad, &issue, &p.kind, &p.publication, &p.block, &p.code, &p.name, &p.width, &p.height, &p.currency, &p.scale, &p.minor, &p.tariffID, &p.effective, &p.revision); err != nil {
					prices.Close()
					return err
				}
				snapshots[ad+"/"+issue] = p
			}
			err = prices.Err()
			prices.Close()
			if err != nil {
				return err
			}
			rows, err := tx.QueryContext(ctx, "SELECT id FROM pressdesk.ads WHERE order_id=$1 FOR UPDATE", id)
			if err != nil {
				return err
			}
			for rows.Next() {
				var ad string
				if err = rows.Scan(&ad); err != nil {
					rows.Close()
					return err
				}
				existingAds[ad] = true
			}
			if err = rows.Close(); err != nil {
				return err
			}
			for _, ad := range in.Ads {
				if ad.ID != "" {
					if !existingAds[ad.ID] || incomingAds[ad.ID] {
						return admin.Conflict
					}
					incomingAds[ad.ID] = true
				}
			}
			for oldID := range existingAds {
				var hasFiles bool
				if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pressdesk.ad_attachments WHERE ad_id=$1)", oldID).Scan(&hasFiles); err != nil {
					return err
				}
				if hasFiles && !incomingAds[oldID] {
					return admin.Conflict
				}
			}
			_, e = tx.ExecContext(ctx, "DELETE FROM pressdesk.ad_issue_history WHERE appearance_id IN(SELECT id FROM pressdesk.ad_issues WHERE ad_id IN(SELECT id FROM pressdesk.ads WHERE order_id=$1))", id)
			if e != nil {
				return e
			}
			_, e = tx.ExecContext(ctx, "DELETE FROM pressdesk.ad_issues WHERE ad_id IN(SELECT id FROM pressdesk.ads WHERE order_id=$1)", id)
			if e != nil {
				return e
			}
			_, e = tx.ExecContext(ctx, "DELETE FROM pressdesk.ads WHERE order_id=$1 AND NOT(id=ANY($2::uuid[]))", id, stringsToAny(mapKeys(incomingAds)))
			if e != nil {
				return e
			}
		}
		if action == "orders.create" {
			if in.Version != 0 {
				return admin.Invalid
			}
			var n int64
			if e := tx.QueryRowContext(ctx, "SELECT nextval('pressdesk.order_numbers')").Scan(&n); e != nil {
				return e
			}
			e := tx.QueryRowContext(ctx, "INSERT INTO pressdesk.orders(number,customer_id,actor,notes) VALUES($1,$2,$3,$4) RETURNING id", fmt.Sprintf("Z-%06d", n), in.CustomerID, actor, strings.TrimSpace(in.Notes)).Scan(&id)
			if e != nil {
				return e
			}
			if _, e = tx.ExecContext(ctx, "INSERT INTO pressdesk.order_status_history(order_id,actor,previous,next,reason) VALUES($1,$2,'','draft','')", id, actor); e != nil {
				return e
			}
		} else {
			_, e = tx.ExecContext(ctx, "UPDATE pressdesk.orders SET notes=$1,version=version+1 WHERE id=$2", strings.TrimSpace(in.Notes), id)
			if e != nil {
				return e
			}
		}
		auditAds := make([]map[string]any, 0, len(in.Ads))
		inputAdIDs := make([]string, 0, len(in.Ads))
		if action == "orders.create" {
			for _, a := range in.Ads {
				if a.ID != "" {
					return admin.Invalid
				}
			}
		}
		for _, a := range in.Ads {
			if !validAd(a) {
				return admin.Invalid
			}
			freeReason := ""
			if a.Kind == "free" {
				freeReason = strings.TrimSpace(a.FreeReason)
			}
			// Serialize bookings with issue status changes, including retained placements.
			lockedIssues, err := tx.QueryContext(ctx, "SELECT id FROM pressdesk.issues WHERE id=ANY($1::uuid[]) ORDER BY id FOR SHARE", a.Issues)
			if err != nil {
				return err
			}
			n := 0
			for lockedIssues.Next() {
				n++
			}
			err = lockedIssues.Err()
			lockedIssues.Close()
			if err != nil {
				return err
			}
			if n != len(a.Issues) {
				return admin.Conflict
			}
			var blockOK bool
			if e := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pressdesk.blocks WHERE id=$1 AND publication_id=$2 AND active FOR SHARE)", a.BlockID, a.PublicationID).Scan(&blockOK); e != nil {
				return e
			}
			if !blockOK {
				return BlockUnavailable
			}
			var p publicationMeta
			e := tx.QueryRowContext(ctx, "SELECT timezone,prefix,pages,active,currency FROM pressdesk.publications WHERE id=$1 FOR SHARE", a.PublicationID).Scan(&p.zone, &p.prefix, &p.pages, &p.active, &p.currency)
			if e != nil {
				return mapped(e)
			}
			if !p.active {
				return admin.Conflict
			}
			unit, err := currency.ParseISO(p.currency)
			if err != nil {
				return admin.Invalid
			}
			currencyScale, _ := currency.Standard.Rounding(unit)
			auditAds = append(auditAds, map[string]any{"kind": a.Kind, "publicationId": a.PublicationID, "blockId": a.BlockID, "issueIds": a.Issues})
			aid := a.ID
			if a.ID != "" {
				result, err := tx.ExecContext(ctx, `UPDATE pressdesk.ads d SET kind=$2,headline=$3,body=$4,contacts=$5,category=$6,free_reason=$7,notes=$8,publication_id=p.id,block_id=b.id,block_code=b.code,block_name=b.name,width=b.width,height=b.height,amount=0,currency=p.currency,scale=$11,version=d.version+1 FROM pressdesk.publications p JOIN pressdesk.blocks b ON b.publication_id=p.id WHERE d.id=$1 AND d.order_id=$9 AND p.id=$10 AND b.id=$12 AND b.active AND b.width<=p.width-2*p.margin AND b.height<=p.height-2*p.margin`, a.ID, a.Kind, strings.TrimSpace(a.Headline), strings.TrimSpace(a.Body), strings.TrimSpace(a.Contacts), strings.TrimSpace(a.Category), freeReason, strings.TrimSpace(a.Notes), id, a.PublicationID, currencyScale, a.BlockID)
				if err != nil {
					return err
				}
				n, err := result.RowsAffected()
				if err != nil || n != 1 {
					return admin.Conflict
				}
			} else {
				e = tx.QueryRowContext(ctx, `INSERT INTO pressdesk.ads(order_id,kind,headline,body,contacts,category,free_reason,notes,publication_id,block_id,block_code,block_name,width,height,amount,currency,scale)
 SELECT $1,$2,$3,$4,$5,$6,$7,$8,p.id,b.id,b.code,b.name,b.width,b.height,0,p.currency,coalesce((SELECT scale FROM pressdesk.tariffs WHERE block_id=b.id AND currency=p.currency ORDER BY effective DESC,revision DESC LIMIT 1),0)
 FROM pressdesk.publications p JOIN pressdesk.blocks b ON b.publication_id=p.id
 WHERE p.id=$9 AND b.id=$10 AND b.active AND (p.width-2*p.margin)>=b.width AND (p.height-2*p.margin)>=b.height
 RETURNING id`, id, a.Kind, strings.TrimSpace(a.Headline), strings.TrimSpace(a.Body), strings.TrimSpace(a.Contacts), strings.TrimSpace(a.Category), freeReason, strings.TrimSpace(a.Notes), a.PublicationID, a.BlockID).Scan(&aid)
				if e != nil {
					return mapped(e)
				}
			}
			inputAdIDs = append(inputAdIDs, aid)
			var count int
			if e = tx.QueryRowContext(ctx, "SELECT count(DISTINCT id) FROM pressdesk.issues WHERE id=ANY($1::uuid[]) AND publication_id=$2 AND status='accepting_ads' AND intake>clock_timestamp()", stringsToAny(a.Issues), a.PublicationID).Scan(&count); e != nil {
				return e
			}
			if count != len(a.Issues) {
				return IntakeClosed
			}
			for _, issue := range a.Issues {
				var code, name string
				var width, height int
				var minor int64
				var tariffID sql.NullString
				var tariffEffective sql.NullString
				var tariffRevision int
				var currency string
				var scale int
				prior, keep := snapshots[a.ID+"/"+issue]
				if keep && prior.kind == a.Kind && prior.publication == a.PublicationID && prior.block == a.BlockID {
					if prior.currency != p.currency {
						return admin.Conflict
					}
					code, name, width, height, currency, scale, minor, tariffID, tariffEffective, tariffRevision = prior.code, prior.name, prior.width, prior.height, prior.currency, prior.scale, prior.minor, prior.tariffID, prior.effective, prior.revision
				} else {
					e = tx.QueryRowContext(ctx, `SELECT b.code,b.name,b.width,b.height,p.currency,coalesce(t.minor,0),coalesce(t.scale,$4),t.id::text,t.effective::text,coalesce(t.revision,0)
 FROM pressdesk.issues i JOIN pressdesk.publications p ON p.id=i.publication_id JOIN pressdesk.blocks b ON b.id=$2
 LEFT JOIN LATERAL(SELECT id,minor,scale,effective,revision FROM pressdesk.tariffs WHERE block_id=b.id AND currency=p.currency AND effective<=i.issue_date ORDER BY effective DESC,revision DESC LIMIT 1)t ON true
					 WHERE i.id=$1 AND i.publication_id=$3 AND i.status='accepting_ads' AND intake>clock_timestamp() AND b.publication_id=p.id AND b.active AND b.starts<=i.issue_date AND (b.ends IS NULL OR b.ends>=i.issue_date) AND b.width<=p.width-2*p.margin AND b.height<=p.height-2*p.margin FOR SHARE OF i,b`, issue, a.BlockID, a.PublicationID, currencyScale).Scan(&code, &name, &width, &height, &currency, &minor, &scale, &tariffID, &tariffEffective, &tariffRevision)
					if errors.Is(e, sql.ErrNoRows) {
						return BlockUnavailable
					}
					if e != nil {
						return e
					}
					if a.Kind == "paid" && minor <= 0 {
						return TariffMissing
					}
					if a.Kind == "free" {
						minor = 0
					}
				}
				var appearanceID string
				if e = tx.QueryRowContext(ctx, "INSERT INTO pressdesk.ad_issues(ad_id,issue_id,amount,currency,scale,tariff_id,tariff_effective,tariff_revision,block_code,block_name,width,height) VALUES($1,$2,$3,$4,$5,nullif($6,'')::uuid,nullif($7,'')::date,$8,$9,$10,$11,$12) RETURNING id", aid, issue, minor, currency, scale, tariffID.String, tariffEffective.String, tariffRevision, code, name, width, height).Scan(&appearanceID); e != nil {
					return e
				}
				if _, e = tx.ExecContext(ctx, "INSERT INTO pressdesk.ad_issue_history(appearance_id,actor,previous,next,reason) VALUES($1,$2,'','planned','')", appearanceID, actor); e != nil {
					return e
				}
			}
		}
		if in.RequestID != "" {
			if _, e = tx.ExecContext(ctx, "INSERT INTO pressdesk.order_requests(request_id,order_id,digest,ad_ids) VALUES($1,$2,$3,$4::uuid[])", in.RequestID, id, digest[:], inputAdIDs); e != nil {
				return e
			}
		}
		out, e = jsonRow(ctx, tx, "SELECT to_jsonb(o) || jsonb_build_object('inputAdIds', $2::text[]) FROM pressdesk.order_cards o WHERE id=$1", id, inputAdIDs)
		if e != nil {
			return e
		}
		return admin.Audit(ctx, tx, q, actor, action, id, before, map[string]any{"version": strconv.Itoa(in.Version + 1), "status": "draft", "ads": auditAds})
	})
	return out, e
}
func stringsToAny(s []string) any { return s }
func mapKeys(values map[string]bool) []string {
	out := make([]string, 0, len(values))
	for key := range values {
		out = append(out, key)
	}
	return out
}
