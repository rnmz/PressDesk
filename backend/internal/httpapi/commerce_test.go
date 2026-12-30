package httpapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"pressdesk/internal/layouts"
	"strings"
	"testing"
)

func checkCommerce(t *testing.T, call func(string, string, string, int) string, pid, pub string) {
	t.Helper()
	get := func(path string) string { return call("GET", path, "", 200) }
	post := func(path, body string, status int) string { return call("POST", path, body, status) }
	customer := `{"name":"Иван Петров","kind":"person","active":true,"email":"i@example.org","phone":"+7 (900) 123-45-67","tags":["VIP"],"notes":"private notes"}`
	var saved struct {
		Customer   *struct{ ID string }
		Duplicates []json.RawMessage
	}
	if e := json.Unmarshal([]byte(post("customers", customer, 200)), &saved); e != nil || saved.Customer == nil {
		t.Fatal("customer creation", e)
	}
	id := saved.Customer.ID
	get("customers/" + id)
	for _, term := range []string{"ПЕТРОВ", "90012345", "I@EXAMPLE", "vip"} {
		if !strings.Contains(get("customers?q="+url.QueryEscape(term)), id) {
			t.Fatal(term)
		}
	}
	other := `{"kind":"organization","name":"ООО Один","legalName":"Ромашка","active":true,"phone":"8 900 123-45-67","tags":[],"taxId":"1234567890"}`
	if e := json.Unmarshal([]byte(post("customers", other, 200)), &saved); e != nil || saved.Customer != nil || len(saved.Duplicates) != 1 {
		t.Fatal("duplicate response", e)
	}
	if strings.Contains(get("customers"), "Ромашка") {
		t.Fatal("saved duplicate")
	}
	post("customers", `{"acknowledge":true,`+other[1:], 200)
	if !strings.Contains(get("customers?kind=organization&q=12345678"), "Ромашка") {
		t.Fatal("organization search")
	}
	edit := `{"version":1,` + strings.Replace(customer[1:], "true", "false", 1)
	call("PUT", "customers/"+id, edit, 200)
	call("PUT", "customers/"+id, edit, 409)
	if !strings.Contains(get("customers?state=inactive"), id) || strings.Contains(get("customers?state=active"), id) {
		t.Fatal("archive")
	}
	if strings.Contains(get("audit"), "private notes") {
		t.Fatal("notes leaked")
	}
	path := "publications/" + pid + "/block-types"
	block := `{"code":"x1","name":"Баннер","active":true,"start":"2089-01-01","end":"2092-12-31","width":120,"height":80,"initial":{"amount":"10.03","currency":"RUB","effective":"2090-01-01","reason":"Начало"}}`
	post(path, strings.Replace(block, "120", "200", 1), 400)
	post(path, strings.Replace(block, "10.03", "10.001", 1), 400)
	post(path, strings.Replace(block, "RUB", "USD", 1), 409)
	if strings.Contains(get(path), "Баннер") {
		t.Fatal("incomplete transaction")
	}
	var b struct{ ID string }
	if e := json.Unmarshal([]byte(post(path, block, 200)), &b); e != nil || b.ID == "" {
		t.Fatal("block", e)
	}
	post(path, block, 409)
	detail := path + "/" + b.ID
	history := detail + "/tariffs"
	if !strings.Contains(get(detail+"?date=2089-12-31"), `"tariff":null`) {
		t.Fatal("premature price")
	}
	if !strings.Contains(get(path+"?date=2090-01-01&available=true"), "10.03") {
		t.Fatal("price missing")
	}
	if strings.Contains(get(path+"?date=2093-01-01&available=true"), b.ID) {
		t.Fatal("expired block")
	}
	rate := `{"version":1,"amount":"15.10","currency":"RUB","reason":"План","effective":"2091-02-01"}`
	post(history, rate, 200)
	post(history, rate, 409)
	post(history, strings.Replace(strings.Replace(rate, `"version":1`, `"version":2`, 1), "15.10", "15.11", 1), 200)
	if !strings.Contains(get(detail+"?date=2091-02-01"), "15.11") || !strings.Contains(get(detail+"?date=2091-01-31"), "10.03") {
		t.Fatal("effective date")
	}
	update := `{"code":"x1","name":"Новый","active":false,"version":3,"start":"2089-01-01","end":"","width":110,"height":80}`
	call("PUT", detail, update, 200)
	if strings.Contains(get(path+"?date=2091-02-01&available=true"), b.ID) {
		t.Fatal("inactive block")
	}
	revisions := get(history)
	if !strings.Contains(revisions, `"through":"2091-01-31"`) || !strings.Contains(revisions, `"superseded":true`) {
		t.Fatal(revisions)
	}
	if strings.Count(revisions, "Баннер") != 3 || !strings.Contains(revisions, "15.10") || !strings.Contains(revisions, "10.03") {
		t.Fatal(revisions)
	}
	var second struct{ ID string }
	json.Unmarshal([]byte(post("publications", strings.Replace(pub, "Вести", "Другое", 1), 200)), &second)
	foreign := "publications/" + second.ID + "/block-types"
	call("GET", foreign+"/"+b.ID, "", 404)
	var foreignBlock struct{ ID string }
	if e := json.Unmarshal([]byte(post(foreign, block, 200)), &foreignBlock); e != nil {
		t.Fatal(e)
	}
	currencyChange := strings.NewReplacer("Вести", "Другое", "RUB", "JPY", "Europe/Moscow", "Asia/Tokyo").Replace(pub)
	call("PUT", "publications/"+second.ID, `{"version":1,`+currencyChange[1:], 200)
	if strings.Contains(get(foreign+"?date=2090-10-10&available=true"), foreignBlock.ID) {
		t.Fatal("old currency reused")
	}
	rates := foreign + "/" + foreignBlock.ID + "/tariffs"
	post(rates, rate, 409)
	yen := strings.Replace(rate, "RUB", "JPY", 1)
	post(rates, yen, 400)
	post(rates, strings.Replace(yen, "15.10", "1000", 1), 200)
	if !strings.Contains(get(foreign+"?date=2091-02-01&available=true"), `"amount":"1000"`) || !strings.Contains(get(rates+"?currency=RUB"), "10.03") {
		t.Fatal("currency history")
	}
	post(foreign+"/"+b.ID+"/tariffs", rate, 404)
}

func checkOrders(t *testing.T, call func(string, string, string, int) string, binary func(string, string, []byte, int) []byte, pid, issueOne, issueTwo string, expire func(bool)) {
	t.Helper()
	post := func(path, body string, status int) string { return call("POST", path, body, status) }
	get := func(path string) string { return call("GET", path, "", 200) }
	var customer struct{ Customer *struct{ ID string } }
	if e := json.Unmarshal([]byte(post("customers", `{"name":"Заказчик теста","kind":"person","active":true,"email":"orders@example.org","tags":[]}`, 200)), &customer); e != nil || customer.Customer == nil {
		t.Fatal("order customer", e)
	}
	blockPath := "publications/" + pid + "/block-types"
	var block struct{ ID string }
	if e := json.Unmarshal([]byte(post(blockPath, `{"code":"order-block","name":"Блок заказа","active":true,"start":"2089-01-01","end":"2092-12-31","width":100,"height":50,"initial":{"amount":"10.03","currency":"RUB","effective":"2090-01-01","reason":"Начальный тариф"}}`, 200)), &block); e != nil || block.ID == "" {
		t.Fatal("order block", e)
	}
	ratePath := blockPath + "/" + block.ID + "/tariffs"
	post(ratePath, `{"version":1,"amount":"20.25","currency":"RUB","reason":"Обновлённый тариф","effective":"2090-01-03"}`, 200)
	body := fmt.Sprintf(`{"version":0,"customerId":"%s","notes":"Проверка заказа","ads":[{"kind":"paid","headline":"Платное объявление","body":"Текст","contacts":"","category":"Услуги","freeReason":"","notes":"","publicationId":"%s","blockId":"%s","issues":["%s","%s"]},{"kind":"free","headline":"Социальное объявление","body":"Текст","contacts":"","category":"Социальное","freeReason":"Поддержка города","notes":"","publicationId":"%s","blockId":"%s","issues":["%s"]}]}`, customer.Customer.ID, pid, block.ID, issueOne, issueTwo, pid, block.ID, issueOne)
	for _, issue := range []string{issueOne, issueTwo} {
		if !strings.Contains(post("orders", body, 409), "INTAKE_CLOSED") {
			t.Fatal("planned issue accepted")
		}
		post("issues/"+issue+"/status", `{"version":1,"status":"accepting_ads"}`, 200)
	}
	var unpriced struct{ ID string }
	if err := json.Unmarshal([]byte(post(blockPath, `{"code":"no-price","name":"No price","active":true,"start":"2089-01-01","end":"","width":50,"height":40}`, 200)), &unpriced); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(post("orders", strings.Replace(body, block.ID, unpriced.ID, 1), 409), "TARIFF_MISSING") {
		t.Fatal("missing tariff error")
	}
	expire(true)
	if !strings.Contains(post("orders", body, 409), "INTAKE_CLOSED") {
		t.Fatal("expired intake")
	}
	expire(false)
	post("orders", strings.Replace(body, `"freeReason":"Поддержка города"`, `"freeReason":""`, 1), 400)
	var order struct {
		ID         string
		InputAdIDs []string
		Status     string
		Version    int
		Ads        []struct {
			AdID     string
			Amount   string
			Currency string
			Issues   []struct {
				ID              string
				AppearanceID    string
				Version         int
				Status          string
				Amount          string
				TariffEffective string
				TariffRevision  int
			}
		}
		Gross []struct{ Currency, Amount string }
	}
	keyed := strings.Replace(body, "{", `{"requestId":"10000000-0000-4000-8000-000000000033",`, 1)
	if e := json.Unmarshal([]byte(post("orders", keyed, 200)), &order); e != nil || order.ID == "" || len(order.Ads) != 2 {
		t.Fatal("order create", e)
	}
	retry := post("orders", keyed, 200)
	if !strings.Contains(retry, order.ID) || !strings.Contains(retry, order.InputAdIDs[0]) {
		t.Fatal("order retry mismatch")
	}
	if !strings.Contains(post("orders", strings.Replace(keyed, "Проверка заказа", "Other", 1), 409), "ORDER_REQUEST_CHANGED") {
		t.Fatal("reused order key")
	}
	if len(order.InputAdIDs) != 2 || order.InputAdIDs[0] != order.Ads[0].AdID || order.InputAdIDs[1] != order.Ads[1].AdID {
		t.Fatal("incorrect input advertisement mapping", order.InputAdIDs)
	}
	if order.Ads[0].Issues[0].Amount != "1003" || order.Ads[0].Issues[1].Amount != "2025" || order.Ads[1].Issues[0].Amount != "0" || len(order.Gross) != 1 || order.Gross[0].Amount != "3028" || order.Ads[0].Issues[0].TariffEffective != "2090-01-01" || order.Ads[0].Issues[1].TariffEffective != "2090-01-03" || order.Ads[0].Issues[1].TariffRevision != 2 {
		t.Fatalf("price snapshot: %+v", order)
	}
	if strings.Contains(get("orders?status=draft"), "3028") == false {
		t.Fatal("order list total")
	}
	if candidate := get("payments/orders/" + order.ID); !strings.Contains(candidate, `"eligible":false`) || !strings.Contains(candidate, "Заказчик теста") {
		t.Fatal("draft payment candidate", candidate)
	}
	draftReceipt := fmt.Sprintf(`{"requestId":"10000000-0000-4000-8000-000000000099","orderId":"%s","currency":"RUB","amount":"1.00","method":"cash"}`, order.ID)
	if response := post("payments", draftReceipt, 409); !strings.Contains(response, "PAYMENT_ORDER_INELIGIBLE") {
		t.Fatal("draft payment error", response)
	}
	png, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	var file struct {
		ID          string
		FileName    string
		ContentType string
		Size        int64
	}
	attachmentPath := fmt.Sprintf("orders/%s/ads/%s/attachments?filename=%s", order.ID, order.Ads[0].AdID, url.QueryEscape("макет.png"))
	binary("POST", attachmentPath, []byte("not an image"), 400)
	if e := json.Unmarshal(binary("POST", attachmentPath, png, 200), &file); e != nil || file.ID == "" || file.ContentType != "image/png" {
		t.Fatal("attachment upload", e)
	}
	list := get(fmt.Sprintf("orders/%s/ads/%s/attachments", order.ID, order.Ads[0].AdID))
	if !strings.Contains(list, file.ID) {
		t.Fatal("attachment listing")
	}
	if got := binary("GET", fmt.Sprintf("orders/%s/ads/%s/attachments/%s/file", order.ID, order.Ads[0].AdID, file.ID), nil, 200); !bytes.Equal(got, png) {
		t.Fatal("attachment download differs")
	}
	post(ratePath, `{"version":2,"amount":"99.99","currency":"RUB","reason":"Новая цена","effective":"2090-01-03"}`, 200)
	edit := fmt.Sprintf(`{"version":1,"customerId":"%s","notes":"Черновик изменён","ads":[{"adId":"%s","kind":"paid","headline":"Изменённый заголовок","body":"Текст","contacts":"","category":"Услуги","freeReason":"","notes":"","publicationId":"%s","blockId":"%s","issues":["%s","%s"]},{"adId":"%s","kind":"free","headline":"Социальное объявление","body":"Текст","contacts":"","category":"Социальное","freeReason":"Поддержка города","notes":"","publicationId":"%s","blockId":"%s","issues":["%s"]}]}`, customer.Customer.ID, order.Ads[0].AdID, pid, block.ID, issueOne, issueTwo, order.Ads[1].AdID, pid, block.ID, issueOne)
	expire(true)
	call("PUT", "orders/"+order.ID, edit, 409)
	expire(false)
	updated := call("PUT", "orders/"+order.ID, edit, 200)
	post("orders", keyed, 409)
	if !strings.Contains(updated, "Черновик изменён") || !strings.Contains(updated, "3028") {
		t.Fatal("draft edit")
	}
	audit := get("audit?q=orders.update")
	for _, private := range []string{"Черновик изменён", "Изменённый заголовок", "Проверка заказа"} {
		if strings.Contains(audit, private) {
			t.Fatal("order content leaked to audit")
		}
	}
	call("PUT", "orders/"+order.ID, edit, 409)
	if !strings.Contains(get(fmt.Sprintf("orders/%s/ads/%s/attachments", order.ID, order.Ads[0].AdID)), file.ID) {
		t.Fatal("draft edit lost attachment")
	}
	var detail struct {
		Order struct {
			ID  string
			Ads []struct {
				Issues []struct{ AppearanceID string }
			}
		}
		Next []string
	}
	if e := json.Unmarshal([]byte(get("orders/"+order.ID)), &detail); e != nil || detail.Order.ID != order.ID || len(detail.Next) != 2 {
		t.Fatal("order detail", e)
	}
	if !strings.Contains(get("orders/"+order.ID), file.ID) {
		t.Fatal("missing attachment in detail")
	}
	assetPath := "issues/" + issueOne + "/layout/assets/" + file.ID
	binary("GET", assetPath, nil, 404)
	post("orders/"+order.ID+"/status", `{"version":1,"status":"confirmed"}`, 409)
	expire(true)
	post("orders/"+order.ID+"/status", `{"version":2,"status":"awaiting_confirmation"}`, 409)
	expire(false)
	if !strings.Contains(post("issues/"+issueOne+"/status", `{"version":2,"status":"cancelled","reason":"test"}`, 409), "ISSUE_HAS_BOOKINGS") {
		t.Fatal("active booking")
	}
	var saved struct{ ID string }
	if e := json.Unmarshal([]byte(post("orders/"+order.ID+"/status", `{"version":2,"status":"awaiting_confirmation","reason":""}`, 200)), &saved); e != nil || saved.ID != order.ID {
		t.Fatal("order workflow", e)
	}
	reportPath := "reports/month?publicationId=" + pid + "&month=2090-01"
	if strings.Contains(get(reportPath), "seller") {
		t.Fatal("unconfirmed sale")
	}
	checkPayments(t, call, order.ID, customer.Customer.ID, order.Ads[0].AdID, detail.Order.Ads[0].Issues[0].AppearanceID)
	post("orders/"+order.ID+"/status", `{"version":3,"status":"cancelled","reason":""}`, 400)
	appearance := detail.Order.Ads[0].Issues[0]
	post("orders/"+order.ID+"/appearances/"+appearance.AppearanceID+"/status", `{"version":1,"status":"prepared"}`, 409)
	expire(true)
	post("orders/"+order.ID+"/status", `{"version":3,"status":"confirmed"}`, 409)
	expire(false)
	post("orders/"+order.ID+"/status", `{"version":3,"status":"confirmed"}`, 200)
	if !strings.Contains(get("orders?issueId="+issueOne+"&status=confirmed"), order.ID) || strings.Contains(get("orders?issueId="+issueOne+"&status=draft"), order.ID) {
		t.Fatal("issue order filter")
	}
	call("GET", "orders?issueId=invalid", "", 400)
	if !strings.Contains(post("orders/"+order.ID+"/status", `{"version":4,"status":"completed"}`, 409), "ORDER_UNFINISHED") {
		t.Fatal("premature completion")
	}
	var report struct {
		Issues []struct{ ID string }
		Sales  []struct {
			Paid, Free     int
			Seller, Amount string
		}
	}
	if err := json.Unmarshal([]byte(get(reportPath)), &report); err != nil || len(report.Issues) != 2 || len(report.Sales) != 2 || report.Sales[0].Seller == "" || report.Sales[0].Paid != 1 {
		t.Fatal("monthly report", get(reportPath))
	}
	for i, stage := range []string{"prepared", "placed", "proofed"} {
		if stage == "placed" {
			if !strings.Contains(post("orders/"+order.ID+"/appearances/"+appearance.AppearanceID+"/status", `{"version":2,"status":"placed"}`, 409), "FRAME_MISSING") {
				t.Fatal("missing frame accepted")
			}
			if !bytes.Equal(binary("GET", assetPath, nil, 200), png) {
				t.Fatal("layout image")
			}
			saveTestLayout(t, call, issueOne)
		}
		post(fmt.Sprintf("orders/%s/appearances/%s/status", order.ID, appearance.AppearanceID), fmt.Sprintf(`{"version":%d,"status":"%s","reason":""}`, i+1, stage), 200)
	}
	post(fmt.Sprintf("orders/%s/appearances/%s/status", order.ID, appearance.AppearanceID), `{"version":4,"status":"published","reason":""}`, 409)
	var layout layouts.State
	if err := json.Unmarshal([]byte(get("issues/"+issueOne+"/layout")), &layout); err != nil {
		t.Fatal(err)
	}
	pageIndex := -1
	for n, p := range layout.Document.Pages {
		if len(p.Elements) > 0 && p.Elements[0].AppearanceID == appearance.AppearanceID {
			pageIndex = n
			break
		}
	}
	if pageIndex < 0 {
		t.Fatal("missing prepared placement")
	}
	layout.Document.Pages[pageIndex].Elements[0].X++
	save := func() {
		data, _ := json.Marshal(layouts.SaveInput{Version: layout.Version, Document: layout.Document})
		call("PUT", "issues/"+issueOne+"/layout", string(data), 200)
		layout.Version++
	}
	save()
	post("orders/"+order.ID+"/appearances/"+appearance.AppearanceID+"/status", `{"version":5,"status":"proofed"}`, 200)
	original := layout.Document.Pages[pageIndex].Elements[0]
	bad := original
	bad.Width--
	layout.Document.Pages[pageIndex].Elements[0] = bad
	invalid, _ := json.Marshal(layouts.SaveInput{Version: layout.Version, Document: layout.Document})
	call("PUT", "issues/"+issueOne+"/layout", string(invalid), 400)
	layout.Document.Pages[pageIndex].Elements = []layouts.Element{original, {ID: "80000000-0000-4000-8000-000000000001", Kind: "rectangle", X: original.X, Y: original.Y, Width: 1, Height: 1}}
	conflict, _ := json.Marshal(layouts.SaveInput{Version: layout.Version, Document: layout.Document})
	call("PUT", "issues/"+issueOne+"/layout", string(conflict), 409)
	layout.Document.Pages[pageIndex].Elements = []layouts.Element{}
	save()
	if !strings.Contains(get("orders/"+order.ID), `"status":"prepared"`) {
		t.Fatal("deleted frame still proofed")
	}
	layout.Document.Pages[pageIndex].Elements = []layouts.Element{original}
	save()
	freeAppearance := detail.Order.Ads[1].Issues[0]
	post(fmt.Sprintf("orders/%s/appearances/%s/status", order.ID, freeAppearance.AppearanceID), `{"version":1,"status":"cancelled","reason":"Клиент отозвал объявление"}`, 200)
	var freed layouts.State
	path := "issues/" + issueOne + "/layout"
	if err := json.Unmarshal([]byte(get(path)), &freed); err != nil || freed.Version != layout.Version+1 || strings.Contains(get(path), freeAppearance.AppearanceID) || !strings.Contains(get(path), appearance.AppearanceID) {
		t.Fatal("cancellation did not release exactly one booking", err)
	}
	stale, _ := json.Marshal(layouts.SaveInput{Version: layout.Version, Document: layout.Document})
	call("PUT", path, string(stale), 409)
	if !strings.Contains(get(path+"/history/"+fmt.Sprint(layout.Version)), freeAppearance.AppearanceID) {
		t.Fatal("history was mutated")
	}
	if !strings.Contains(get("orders/"+order.ID), "Клиент отозвал объявление") {
		t.Fatal("appearance reason history missing")
	}
	post("orders/"+order.ID+"/status", `{"version":4,"status":"cancelled","reason":"Клиент отказался"}`, 200)
	post(fmt.Sprintf("orders/%s/appearances/%s/status", order.ID, appearance.AppearanceID), `{"version":4,"status":"published","reason":""}`, 409)
	if strings.Contains(get(path), appearance.AppearanceID) {
		t.Fatal("order cancellation left a frame")
	}
	if !strings.Contains(get("orders/"+order.ID), `"currencyTotals":[]`) {
		t.Fatal("cancelled placements remain in active total")
	}
	var cancelled struct {
		Order struct {
			Gross []json.RawMessage
			Ads   []struct{ Amount string }
		}
	}
	if err := json.Unmarshal([]byte(get("orders/"+order.ID)), &cancelled); err != nil {
		t.Fatal(err)
	}
	if len(cancelled.Order.Gross) != 0 {
		t.Fatal("cancelled placements remain in gross")
	}
	for _, ad := range cancelled.Order.Ads {
		if ad.Amount != "0" {
			t.Fatalf("cancelled placements remain in advertisement total: %+v", ad)
		}
	}

	var second struct {
		ID  string
		Ads []struct {
			Issues []struct {
				ID, AppearanceID string
				IssuePublished   bool
			}
		}
	}
	if e := json.Unmarshal([]byte(post("orders", body, 200)), &second); e != nil {
		t.Fatal(e)
	}
	var placement string
	for _, ad := range second.Ads {
		for _, issue := range ad.Issues {
			if issue.ID == issueTwo {
				placement = issue.AppearanceID
				if issue.IssuePublished {
					t.Fatal("unpublished issue marked published")
				}
			}
		}
	}
	if placement == "" {
		t.Fatal("missing second placement")
	}
	post("orders/"+second.ID+"/status", `{"version":1,"status":"awaiting_confirmation"}`, 200)
	post("orders/"+second.ID+"/status", `{"version":2,"status":"confirmed"}`, 200)
	post("orders/"+second.ID+"/status", `{"version":3,"status":"in_progress"}`, 200)
	if !strings.Contains(post("orders/"+second.ID+"/status", `{"version":4,"status":"completed"}`, 409), "ORDER_UNFINISHED") {
		t.Fatal("premature completion")
	}
	for i, stage := range []string{"layout_in_progress", "proofing"} {
		post("issues/"+issueTwo+"/status", fmt.Sprintf(`{"version":%d,"status":"%s"}`, i+2, stage), 200)
	}
	if !strings.Contains(post("issues/"+issueTwo+"/status", `{"version":4,"status":"approved_for_print"}`, 409), "ISSUE_NOT_PRINT_READY") {
		t.Fatal("unproofed placement")
	}
	if !strings.Contains(get("issues/"+issueTwo), `"pendingPlacements":`) {
		t.Fatal("missing print readiness")
	}
	for i, stage := range []string{"prepared", "placed", "proofed"} {
		if stage == "placed" {
			saveTestLayout(t, call, issueTwo)
		}
		post(fmt.Sprintf("orders/%s/appearances/%s/status", second.ID, placement), fmt.Sprintf(`{"version":%d,"status":"%s"}`, i+1, stage), 200)
	}
	post("issues/"+issueTwo+"/status", `{"version":4,"status":"approved_for_print"}`, 200)
	exportTestLayout(t, call, issueTwo)
	post("issues/"+issueTwo+"/status", `{"version":6,"status":"published"}`, 200)
	post("issues/"+issueTwo+"/status", `{"version":7,"status":"archived"}`, 200)
	if !strings.Contains(get("orders/"+second.ID), `"issuePublished":true`) {
		t.Fatal("archived publication history missing")
	}
	post(fmt.Sprintf("orders/%s/appearances/%s/status", second.ID, placement), `{"version":4,"status":"published"}`, 200)
	if response := post("orders/"+second.ID+"/status", `{"version":4,"status":"cancelled","reason":"Cancel"}`, 409); !strings.Contains(response, "ORDER_HAS_PUBLISHED") {
		t.Fatal("published order cancellation", response)
	}
}
