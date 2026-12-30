package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"pressdesk/internal/layouts"
)

// The HTTP integration test exercises persistence with a deterministic renderer.
// Chromium itself is covered by the optional renderer integration test.
type testPDFRenderer struct{}

func (testPDFRenderer) Render(_ context.Context, html []byte, _ layouts.Document) ([]byte, string, error) {
	n := bytes.Count(html, []byte(`<section class="page">`))
	var out strings.Builder
	out.WriteString("%PDF-1.4\n")
	for range n {
		out.WriteString("/Type /Page\n")
	}
	out.WriteString("%%EOF")
	return []byte(out.String()), "test-renderer/1", nil
}

func saveTestLayout(t *testing.T, call func(string, string, string, int) string, issue string) {
	t.Helper()
	var state layouts.State
	if err := json.Unmarshal([]byte(call("GET", "issues/"+issue+"/layout", "", 200)), &state); err != nil {
		t.Fatal(err)
	}
	for i := range state.Document.Pages {
		p := &state.Document.Pages[i]
		id := fmt.Sprintf("10000000-0000-4000-8000-%012d", i+1)
		if i < len(state.Ads) {
			a := state.Ads[i]
			p.Elements = []layouts.Element{{ID: id, Kind: "ad", AppearanceID: a.ID, Width: a.Width, Height: a.Height}}
		} else {
			p.Elements = []layouts.Element{{ID: id, Kind: "text", X: state.Document.Margin, Y: state.Document.Margin, Width: 30, Height: 10, Text: "Page", FontSize: 10}}
		}
	}
	body, err := json.Marshal(layouts.SaveInput{Version: state.Version, Document: state.Document})
	if err != nil {
		t.Fatal(err)
	}
	call("PUT", "issues/"+issue+"/layout", string(body), 200)
}

func exportTestLayout(t *testing.T, call func(string, string, string, int) string, issue string) {
	t.Helper()
	var state layouts.State
	if err := json.Unmarshal([]byte(call("GET", "issues/"+issue+"/layout", "", 200)), &state); err != nil {
		t.Fatal(err)
	}
	proofPath := "issues/" + issue + "/layout/proof"
	call("POST", proofPath, "missing", 403)
	call("POST", proofPath, fmt.Sprintf(`{"version":%d,"page":1}`, state.Version+1), 409)
	call("POST", proofPath, fmt.Sprintf(`{"version":%d,"page":0}`, state.Version), 400)
	if pdf := call("POST", proofPath, fmt.Sprintf(`{"version":%d,"page":1}`, state.Version), 200); strings.Count(pdf, "/Type /Page") != 1 {
		t.Fatal("expected one proof page")
	}
	var after layouts.State
	if err := json.Unmarshal([]byte(call("GET", "issues/"+issue+"/layout", "", 200)), &after); err != nil || after.Status != state.Status || len(after.Exports) != len(state.Exports) {
		t.Fatal("proof modified issue")
	}
	var result layouts.Export
	body := fmt.Sprintf(`{"version":%d}`, state.Version)
	if err := json.Unmarshal([]byte(call("POST", "issues/"+issue+"/exports", body, 200)), &result); err != nil || result.ID == "" || result.SHA256 == "" {
		t.Fatal("export", err)
	}
	if pdf := call("GET", strings.TrimPrefix(result.DownloadURL, "/api/v1/"), "", 200); !strings.HasPrefix(pdf, "%PDF-") {
		t.Fatal("missing PDF")
	}
}
