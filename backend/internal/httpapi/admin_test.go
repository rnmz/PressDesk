package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"pressdesk/internal/admin"
	"pressdesk/internal/database"
	"strings"
	"testing"
)

func TestAdministration(t *testing.T) {
	raw := os.Getenv("PRESSDESK_TEST_DATABASE_URL")
	if raw == "" {
		t.Skip("requires disposable database")
	}
	root, e := sql.Open("pgx", raw)
	if e != nil {
		t.Fatal(e)
	}
	defer root.Close()
	name := "test_" + strings.ToLower(rand.Text())
	if _, e = root.Exec("CREATE DATABASE " + name); e != nil {
		t.Fatal(e)
	}
	defer root.Exec("DROP DATABASE " + name)
	uri, e := url.Parse(raw)
	if e != nil {
		t.Fatal(e)
	}
	uri.Path = "/" + name
	db, e := database.Open(t.Context(), uri.String())
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	code := rand.Text() + rand.Text()
	h := Router(func(context.Context) error { return nil }, API{Service: admin.Service{DB: db, SetupToken: code}, Secure: true, StorageRoot: t.TempDir(), Renderer: testPDFRenderer{}})
	var cookie *http.Cookie
	call := func(method, path, body string, status int) string {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1/"+path, strings.NewReader(body))
		if cookie != nil {
			r.AddCookie(cookie)
		}
		r.Header.Set("Content-Type", "application/json")
		if body != "missing" {
			r.Header.Set("X-PressDesk", "1")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s got %d: %s", method, path, w.Code, w.Body.String())
		}
		if cs := w.Result().Cookies(); len(cs) > 0 {
			cookie = cs[0]
			if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteStrictMode {
				t.Fatal("unsafe cookie")
			}
		}
		return w.Body.String()
	}
	binary := func(method, path string, body []byte, status int) []byte {
		t.Helper()
		r := httptest.NewRequest(method, "/api/v1/"+path, bytes.NewReader(body))
		if cookie != nil {
			r.AddCookie(cookie)
		}
		r.Header.Set("Content-Type", "application/octet-stream")
		r.Header.Set("X-PressDesk", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s got %d: %s", method, path, w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	post := func(path, b string, status int) string { return call("POST", path, b, status) }
	get := func(path string) string { return call("GET", path, "", 200) }
	id := func(raw string) string {
		var v struct{ ID string }
		if json.Unmarshal([]byte(raw), &v) != nil || v.ID == "" {
			t.Fatal(raw)
		}
		return v.ID
	}
	login := `{"email":"a@example.org","password":"testing-password"}`
	setup := fmt.Sprintf(`{"name":"Анна","code":"%s",%s`, code, login[1:])
	get("auth/setup")
	post("auth/setup", login, 403)
	post("auth/setup", setup, 200)
	post("auth/setup", setup, 409)
	post("auth/login", "missing", 403)
	post("auth/login", login, 200)
	boss := cookie
	checkPermissionBoundaries(t, admin.Service{DB: db, SetupToken: code}, admin.Request{Token: boss.Value})
	var m admin.Identity
	if e = json.Unmarshal([]byte(get("auth/me")), &m); e != nil || !m.Can("users.manage") {
		t.Fatal(m)
	}
	rolesPage := get("roles")
	for _, name := range []string{"Administrator", "Operator", "Editor", "Viewer"} {
		if !strings.Contains(rolesPage, `"name":"`+name+`"`) {
			t.Fatalf("missing English default role %s: %s", name, rolesPage)
		}
	}
	if strings.Contains(rolesPage, "Администратор") {
		t.Fatal("Russian default role remains")
	}
	get("permissions")
	for i := range 31 {
		post("roles", fmt.Sprintf(`{"name":"role%d","permissions":[]}`, i), 200)
	}
	var page admin.Page
	if json.Unmarshal([]byte(get("roles?q=role")), &page) != nil || len(page.Items) != 30 || page.Next == "" {
		t.Fatal("pagination")
	}
	if json.Unmarshal([]byte(get("roles?q=role&cursor="+page.Next)), &page) != nil || len(page.Items) != 1 {
		t.Fatal("next page")
	}
	get("users?q=example")
	call("PUT", "roles/"+m.Roles[0], `{"name":"Admin","permissions":[],"version":1}`, 409)
	role := id(post("roles", `{"name":"Читатель","permissions":["publications.read"]}`, 200))
	user := fmt.Sprintf(`{"name":"Кирилл","email":"b@example.org","active":true,"roles":["%s"],"password":"testing-password"}`, role)
	uid := id(post("users", user, 200))
	post("users", user, 409)
	pub := `{"name":"Вести","active":true,"currency":"RUB","timezone":"Europe/Moscow","width":210,"height":297,"margin":10,"pages":8,"bleed":3,"prefix":"№","description":""}`
	post("publications", strings.Replace(pub, "210", "1", 1), 400)
	pid := id(post("publications", pub, 200))
	checkCommerce(t, call, pid, pub)
	designPath := "publications/" + pid + "/design"
	designInput := `{"version":0,"ink":"#202020","accent":"#226633","columns":3,"gap":4,"masters":[{"header":"Front {issue}"},{"footer":"{page} / {pages}"},{"header":"Last"}],"blocks":[]}`
	call("PUT", designPath, designInput, 200)
	call("PUT", designPath, designInput, 409)
	call("PUT", designPath, strings.Replace(designInput, "#202020", "red", 1), 400)
	if !strings.Contains(get(designPath), "Front {issue}") {
		t.Fatal("design not saved")
	}
	rules := "publications/" + pid + "/schedules"
	get(rules)
	plan := `{"version":0,"frequency":"daily","start":"2090-01-01","end":"","weekdays":[],"day":1,"skip":["2090-01-02"],"extra":[],"intake":{"days":1,"clock":"14:00"},"layout":null,"proof":null}`
	call("PUT", rules, plan, 200)
	call("PUT", rules, plan, 409)
	gen := `{"from":"2090-01-01","to":"2090-01-03","version":1,"preview":false}`
	list := "issues?publicationId=" + pid + "&from=2090-01-01&to=2090-01-31"
	post(rules+"/generate", strings.Replace(gen, "false", "true", 1), 200)
	if strings.Contains(get(list), "planned") {
		t.Fatal("preview created issues")
	}
	if !strings.Contains(post(rules+"/generate", gen, 200), `"created":2`) {
		t.Fatal("generation")
	}
	var issues struct{ Items []struct{ ID, Intake string } }
	if json.Unmarshal([]byte(get(list)), &issues) != nil || len(issues.Items) != 2 || !strings.Contains(issues.Items[0].Intake, "11:00") {
		t.Fatal(get(list))
	}
	checkOrders(t, call, binary, pid, issues.Items[0].ID, issues.Items[1].ID, func(expired bool) {
		_, err := db.Exec("UPDATE pressdesk.issues SET intake=CASE WHEN $2 THEN clock_timestamp() ELSE $3::timestamptz END WHERE id=$1", issues.Items[0].ID, expired, issues.Items[0].Intake)
		if err != nil {
			t.Fatal(err)
		}
	})
	if !strings.Contains(get("issues?publicationId="+pid+"&from=2089-12-01&to=2089-12-31&basis=deadline"), issues.Items[0].ID) {
		t.Fatal("December intake missing")
	}
	issuePath := "issues/" + issues.Items[0].ID
	manual := fmt.Sprintf(`{"publicationId":"%s","version":0,"number":0,"pages":12,"date":"2090-01-04","intake":"2090-01-03T12:00","layout":"","proof":""}`, pid)
	update := strings.Replace(manual, `"version":0`, `"version":2`, 1)
	if !strings.Contains(call("PUT", issuePath, update, 409), "ISSUE_HAS_BOOKINGS") {
		t.Fatal("moved booked issue")
	}
	update = strings.ReplaceAll(strings.ReplaceAll(update, "2090-01-04", "2090-01-01"), "2090-01-03", "2089-12-31")
	if !strings.Contains(call("PUT", issuePath, update, 409), "LAYOUT_PAGES_LOCKED") {
		t.Fatal("resized saved layout")
	}
	call("PUT", issuePath, strings.Replace(update, `"pages":12`, `"pages":8`, 1), 200)
	other := id(post("issues", manual, 200))
	moved := strings.Replace(strings.Replace(manual, `"version":0`, `"version":1`, 1), "2090-01-04", "2090-01-07", 1)
	call("PUT", "issues/"+other, moved, 200)
	if !strings.Contains(post(rules+"/generate", gen, 200), `"created":0`) {
		t.Fatal("regenerated moved issue")
	}
	post("issues", strings.Replace(manual, "2090-01-04", "2090-01-07", 1), 409)
	added := id(post("issues", strings.Replace(manual, "2090-01-04", "2090-01-05", 1), 200))
	post("issues/"+added+"/status", `{"version":1,"status":"cancelled"}`, 400)
	post("issues/"+added+"/status", `{"version":1,"status":"cancelled","reason":"Праздник"}`, 200)
	post(issuePath+"/status", `{"version":1,"status":"accepting_ads"}`, 409)
	post(issuePath+"/status", `{"version":3,"status":"published"}`, 400)
	emptyIssue := id(post("issues", strings.Replace(manual, "2090-01-04", "2090-01-06", 1), 200))
	for i, stage := range []string{"accepting_ads", "layout_in_progress", "proofing"} {
		post("issues/"+emptyIssue+"/status", fmt.Sprintf(`{"version":%d,"status":"%s"}`, i+1, stage), 200)
	}
	post("issues/"+emptyIssue+"/status", `{"version":4,"status":"approved_for_print"}`, 409)
	saveTestLayout(t, call, emptyIssue)
	post("issues/"+emptyIssue+"/status", `{"version":4,"status":"approved_for_print"}`, 200)
	post("issues/"+emptyIssue+"/status", `{"version":5,"status":"exported"}`, 409)
	exportTestLayout(t, call, emptyIssue)
	exportTestLayout(t, call, emptyIssue)
	saveTestLayout(t, call, emptyIssue)
	post("issues/"+emptyIssue+"/status", `{"version":7,"status":"published"}`, 400)
	post("issues/"+emptyIssue+"/status", `{"version":7,"status":"approved_for_print"}`, 200)
	exportTestLayout(t, call, emptyIssue)
	post("issues/"+emptyIssue+"/status", `{"version":9,"status":"published"}`, 200)
	post("issues/"+emptyIssue+"/status", `{"version":10,"status":"archived"}`, 200)
	if !strings.Contains(get("issues/"+emptyIssue), "published") {
		t.Fatal("missing history")
	}
	edit := `{"version":1,` + strings.Replace(pub[1:], "true", "false", 1)
	call("PUT", "publications/"+pid, edit, 200)
	call("PUT", "publications/"+pid, edit, 409)
	if strings.Contains(get("publications?state=active"), pid) || !strings.Contains(get("publications?state=inactive"), pid) {
		t.Fatal("wrong publication filter")
	}
	call("GET", "publications?state=bad", "", 400)
	if !strings.Contains(get("publications"), "false") {
		t.Fatal("archive missing")
	}
	if strings.Contains(get("audit"), "testing-password") {
		t.Fatal("secret in audit")
	}
	cookie = nil
	call("GET", "users", "", 401)
	login2 := strings.Replace(login, "a@", "b@", 1)
	post("auth/login", login2, 200)
	reader := cookie
	call("GET", "customers", "", 403)
	call("GET", "orders", "", 403)
	call("GET", "payments", "", 403)
	call("GET", "payments/orders", "", 403)
	binary("POST", "orders/00000000-0000-0000-0000-000000000001/ads/00000000-0000-0000-0000-000000000002/attachments?filename=test.png", []byte("x"), 403)
	post("customers", "{}", 403)
	post("orders", "{}", 403)
	call("GET", "publications/"+pid+"/block-types", "", 403)
	post("publications/"+pid+"/block-types", "{}", 403)
	get(list)
	post("issues", manual, 403)
	call("PUT", rules, plan, 403)
	get("publications")
	post("publications", pub, 403)
	call("GET", "audit", "", 403)
	cookie = boss
	scope := id(post("publications", strings.Replace(pub, "Вести", "Тест доступа", 1), 200))
	catalog := "publications/" + scope + "/block-types"
	call("PUT", "roles/"+role, `{"name":"Читатель","permissions":["blocks.manage","customers.read"],"version":1}`, 200)
	cookie = reader
	get("customers")
	post("customers", "{}", 403)
	draft := `{"name":"Строка","code":"L","width":60,"height":10,"start":"2000-01-01","end":"","active":true}`
	post(catalog, `{"initial":{},`+draft[1:], 403)
	bid := id(post(catalog, draft, 200))
	rates := catalog + "/" + bid + "/tariffs"
	post(rates, "{}", 403)
	cookie = boss
	call("PUT", "roles/"+role, `{"name":"Читатель","permissions":["tariffs.manage"],"version":2}`, 200)
	cookie = reader
	post(catalog, draft, 403)
	call("GET", "customers", "", 403)
	back := `{"amount":"1.00","currency":"RUB","reason":"Проверка","effective":"2001-01-01","version":1}`
	if !strings.Contains(post(rates, back, 400), "BACKDATED_PRICE") {
		t.Fatal("accepted backdate")
	}
	post(rates, strings.Replace(back, "2001-01-01", "2091-01-01", 1), 200)
	get(rates)
	cookie = boss
	call("PUT", "roles/"+role, `{"name":"Читатель","permissions":[],"version":3}`, 200)
	cookie = reader
	call("GET", "publications", "", 403)
	cookie = boss
	call("PUT", "users/"+uid, `{"version":1,`+strings.Replace(user[1:], "true", "false", 1), 200)
	cookie = reader
	call("GET", "auth/me", "", 401)
	post("auth/login", login2, 401)
	cookie = boss
	post("auth/password", `{"current":"testing-password","password":"changed-passphrase"}`, 200)
	cookie = boss
	call("GET", "auth/me", "", 401)
	post("auth/login", login, 401)
	post("auth/login", strings.Replace(login, "testing-password", "changed-passphrase", 1), 200)
	old := cookie
	post("auth/logout", "{}", 200)
	cookie = old
	call("GET", "auth/me", "", 401)
}
