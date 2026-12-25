package layouts

import (
	"bytes"
	"context"
	"encoding/base64"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"pressdesk/internal/media"
)

func testDocument() Document {
	return Document{SchemaVersion: 1, Width: 210, Height: 297, Margin: 10, Bleed: 3, Pages: []Page{
		{Number: 1, Elements: []Element{{ID: "10000000-0000-4000-8000-000000000001", Kind: "text", X: 10, Y: 10, Width: 100, Height: 30, Text: "Пример <script>", FontSize: 14}}},
		{Number: 2, Elements: []Element{{ID: "10000000-0000-4000-8000-000000000002", Kind: "text", X: 10, Y: 10, Width: 100, Height: 30, Text: "Page two", FontSize: 14}}},
	}}
}
func TestRenderReadyChecksBodyAttribute(t *testing.T) {
	if renderReady([]byte(`<html><body data-render-status="overflow"><div>data-render-status="ready"</div></body></html>`)) {
		t.Fatal("user content matched the readiness marker")
	}
	if !renderReady([]byte(`<html><body data-render-status="ready"><div>ok</div></body></html>`)) {
		t.Fatal("ready body attribute not detected")
	}
}
func TestLayoutValidation(t *testing.T) {
	d := testDocument()
	if err := validate(d); err != nil {
		t.Fatal(err)
	}
	d.Pages[0].Elements[0].X = -1
	if validate(d) == nil {
		t.Fatal("accepted out-of-bounds element")
	}
	d = testDocument()
	d.Pages[1].Elements[0].ID = d.Pages[0].Elements[0].ID
	if validate(d) == nil {
		t.Fatal("accepted duplicate ID")
	}
	d = testDocument()
	d.Pages[0].Elements = append(d.Pages[0].Elements, Element{ID: "10000000-0000-4000-8000-000000000003", Kind: "line", X: 11, Y: 11, Width: 10, Height: 1})
	if !strings.Contains(strings.Join(problems(d, nil), ","), "OVERLAP") {
		t.Fatal("overlap not detected")
	}
	html, err := RenderHTML(d, nil, media.Store{})
	if err != nil || !bytes.Contains(html, []byte("&lt;script&gt;")) {
		t.Fatal("unsafe text rendering", err)
	}
}

func TestChromiumPDF(t *testing.T) {
	path := os.Getenv("PRESSDESK_TEST_CHROMIUM")
	if path == "" {
		t.Skip("requires a local Chromium executable")
	}
	d := testDocument()
	store := media.Store{Root: t.TempDir()}
	image, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	file, err := store.Put(bytes.NewReader(image), "image.png")
	if err != nil {
		t.Fatal(err)
	}
	d.Pages[1].Elements[0] = Element{ID: "10000000-0000-4000-8000-000000000002", Kind: "ad", X: 10, Y: 10, Width: 50, Height: 50, AppearanceID: "10000000-0000-4000-8000-000000000004"}
	html, err := RenderHTML(d, map[string]resolved{d.Pages[1].Elements[0].ID: {Key: file.Key, MIME: file.MIME, SHA: file.SHA256}}, store)
	if err != nil {
		t.Fatal(err)
	}
	pdf, _, err := (Chromium{Path: path}).Render(context.Background(), html)
	if err != nil {
		t.Fatal(err)
	}
	if countPDFPages(pdf) != 2 {
		t.Fatalf("expected 2 pages, got %d", countPDFPages(pdf))
	}
	box := regexp.MustCompile(`/MediaBox\s*\[\s*0\s+0\s+([0-9.]+)\s+([0-9.]+)\s*\]`).FindSubmatch(pdf)
	if len(box) != 3 {
		t.Fatal("missing PDF page dimensions")
	}
	w, _ := strconv.ParseFloat(string(box[1]), 64)
	h, _ := strconv.ParseFloat(string(box[2]), 64)
	if diff := w - 210*72/25.4; diff < -2 || diff > 2 {
		t.Fatalf("unexpected page width: %v", w)
	}
	if diff := h - 297*72/25.4; diff < -2 || diff > 2 {
		t.Fatalf("unexpected page height: %v", h)
	}
	d.Pages[0].Elements[0].Width = 1
	d.Pages[0].Elements[0].Height = 1
	html, err = RenderHTML(d, map[string]resolved{d.Pages[1].Elements[0].ID: {Key: file.Key, MIME: file.MIME, SHA: file.SHA256}}, store)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = (Chromium{Path: path}).Render(context.Background(), html); err != NotReady {
		t.Fatalf("expected overflow error, got %v", err)
	}
}
