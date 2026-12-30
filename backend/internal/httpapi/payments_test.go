package httpapi

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func checkPayments(t *testing.T, call func(string, string, string, int) string, order, customer, ad, appearance string) {
	t.Helper()
	request := func(n int) string { return fmt.Sprintf("10000000-0000-4000-8000-%012d", n) }
	receipt := func(n int, amount string) string {
		return fmt.Sprintf(`{"requestId":"%s","orderId":"%s","currency":"RUB","amount":"%s","method":"card"}`, request(n), order, amount)
	}
	post := func(path, body string, status int) string { return call("POST", path, body, status) }
	var p struct {
		ID, Amount, Available, Allocated, Refunded string
		Events                                     []struct{ ID string }
	}
	if err := json.Unmarshal([]byte(post("payments", receipt(1, "20.00"), 200)), &p); err != nil || p.ID == "" || p.Available != "2000" {
		t.Fatal("receipt", p, err)
	}
	call("GET", "payments/"+p.ID, "", 200)
	var replay struct{ ID string }
	if err := json.Unmarshal([]byte(post("payments", receipt(1, "20.00"), 200)), &replay); err != nil || replay.ID != p.ID {
		t.Fatal("retry", err)
	}
	post("payments", receipt(1, "19.00"), 409)
	if response := post("payments", receipt(2, "20.00"), 409); !strings.Contains(response, "PAYMENT_EXCEEDS_BALANCE") {
		t.Fatal("overpayment error", response)
	}
	if response := post("payments", fmt.Sprintf(`{"requestId":"%s","orderId":"%s","currency":"rub","amount":"1.00","method":"card"}`, request(40), order), 400); !strings.Contains(response, "VALIDATION_ERROR") {
		t.Fatal("invalid currency accepted", response)
	}
	if response := post("payments", fmt.Sprintf(`{"requestId":"%s","orderId":"%s","currency":"USD","amount":"1.00","method":"card"}`, request(41), order), 409); !strings.Contains(response, "PAYMENT_EXCEEDS_BALANCE") {
		t.Fatal("receipt without active total", response)
	}
	post("payments", receipt(3, "0.001"), 400)
	event := func(n int, kind, amount, target, id, reason string) string {
		return fmt.Sprintf(`{"requestId":"%s","kind":"%s","amount":"%s","target":"%s","targetId":"%s","reason":"%s"}`, request(n), kind, amount, target, id, reason)
	}
	path := "payments/" + p.ID + "/events"
	var allocation struct {
		Allocated, Available string
		Events               []struct{ ID string }
	}
	if err := json.Unmarshal([]byte(post(path, event(4, "allocate", "10.03", "appearance", appearance, ""), 200)), &allocation); err != nil || allocation.Allocated != "1003" || allocation.Available != "997" || len(allocation.Events) != 1 {
		t.Fatal("allocation", allocation, err)
	}
	var replayed struct{ Events []struct{ ID string } }
	if err := json.Unmarshal([]byte(post(path, event(4, "allocate", "10.03", "appearance", appearance, ""), 200)), &replayed); err != nil || len(replayed.Events) != 1 || replayed.Events[0].ID != allocation.Events[0].ID {
		t.Fatal("allocation retry duplicated an event", replayed, err)
	}
	post(path, event(4, "allocate", "10.02", "appearance", appearance, ""), 409)
	post(path, event(17, "allocate", "0.01", "order", request(999), ""), 400)
	post(path, event(18, "refund", "0.01", "", "", ""), 400)
	if response := post(path, event(5, "allocate", "0.01", "appearance", appearance, ""), 409); !strings.Contains(response, "PAYMENT_TARGET_EXCEEDED") {
		t.Fatal("target capacity error", response)
	}
	post(path, event(91, "allocate", "0.01", "ad", ad, ""), 409)
	post(path, event(6, "allocate", "10.00", "ad", ad, ""), 409)
	if response := post(path, event(7, "refund", "10.00", "", "", "Correction"), 409); !strings.Contains(response, "PAYMENT_EXCEEDS_AVAILABLE") {
		t.Fatal("available balance error", response)
	}
	if response := post("orders/"+order+"/status", `{"version":3,"status":"cancelled","reason":"Cancel"}`, 409); !strings.Contains(response, "ORDER_HAS_PAYMENTS") {
		t.Fatal("cancellation with funds", response)
	}
	if response := post("orders/"+order+"/appearances/"+appearance+"/status", `{"version":1,"status":"cancelled","reason":"Cancel"}`, 409); !strings.Contains(response, "ORDER_HAS_PAYMENTS") {
		t.Fatal("appearance cancellation with funds", response)
	}
	post(path, event(8, "release", "4.00", "", allocation.Events[0].ID, "Correction"), 200)
	targets := call("GET", "payments/orders/"+order+"/targets?currency=RUB", "", 200)
	var choices struct {
		Items []struct {
			ID, Kind string
			Capacity *string
		}
	}
	if err := json.Unmarshal([]byte(targets), &choices); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, c := range choices.Items {
		if c.Kind == "ad" {
			t.Fatal("mixed allocation offered")
		}
		if c.ID == appearance && c.Capacity != nil && *c.Capacity == "400" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing released capacity", targets)
	}
	post(path, event(19, "release", "6.04", "", allocation.Events[0].ID, "Correction"), 409)
	post(path, event(16, "release", "6.03", "", allocation.Events[0].ID, "Correction"), 200)
	if response := post(path, event(9, "release", "0.01", "", allocation.Events[0].ID, "Correction"), 409); !strings.Contains(response, "PAYMENT_RELEASE_EXCEEDED") {
		t.Fatal("release capacity error", response)
	}
	post(path, event(10, "refund", "5.00", "", "", "Correction"), 200)
	post(path, event(11, "reverse", "20.00", "", "", "Correction"), 409)
	post(path, event(12, "refund", "15.00", "", "", "Correction"), 200)
	post(path, event(13, "refund", "0.01", "", "", "Correction"), 409)
	var second struct{ ID string }
	if err := json.Unmarshal([]byte(post("payments", receipt(14, "1.00"), 200)), &second); err != nil {
		t.Fatal(err)
	}
	post("payments/"+second.ID+"/events", event(15, "reverse", "1.00", "", "", "Mistake"), 200)
	var third struct{ ID string }
	if err := json.Unmarshal([]byte(post("payments", receipt(20, "5.00"), 200)), &third); err != nil || third.ID == "" {
		t.Fatal("third receipt", err)
	}
	thirdPath := "payments/" + third.ID + "/events"
	var thirdEvents struct{ Events []struct{ ID string } }
	if err := json.Unmarshal([]byte(post(thirdPath, event(21, "allocate", "2.00", "order", order, ""), 200)), &thirdEvents); err != nil || len(thirdEvents.Events) != 1 {
		t.Fatal("order allocation", err)
	}
	orderAllocation := thirdEvents.Events[0].ID
	if err := json.Unmarshal([]byte(post(thirdPath, event(22, "allocate", "3.00", "ad", ad, ""), 200)), &thirdEvents); err != nil || len(thirdEvents.Events) != 2 {
		t.Fatal("advertisement allocation", err)
	}
	adAllocation := thirdEvents.Events[1].ID
	post(thirdPath, event(23, "allocate", "0.01", "ad", ad, ""), 409)
	post(thirdPath, event(24, "reverse", "5.00", "", "", "Mistake"), 409)
	post(thirdPath, event(25, "release", "1.00", "", allocation.Events[0].ID, "Correction"), 404)
	post(thirdPath, event(26, "release", "2.00", "", orderAllocation, "Correction"), 200)
	post(thirdPath, event(92, "allocate", "0.01", "appearance", appearance, ""), 409)
	post(thirdPath, event(27, "release", "3.00", "", adAllocation, "Correction"), 200)
	post(thirdPath, event(28, "refund", "5.00", "", "", "Correction"), 200)
	for _, path := range []string{"orders/" + order + "/payment-balance", "customers/" + customer + "/payment-balances", "payments?orderId=" + order, "payments/orders", "payments/orders/" + order + "/targets?currency=RUB"} {
		if got := call("GET", path, "", 200); got == "" {
			t.Fatal(path)
		}
	}
}
