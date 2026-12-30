package layouts

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	stdhtml "html"
	"math"
	"os"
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
	pdf, _, err := (Chromium{Path: path}).Render(context.Background(), html, d)
	if err != nil {
		t.Fatal(err)
	}
	if countPDFPages(pdf) != 2 {
		t.Fatalf("expected 2 pages, got %d", countPDFPages(pdf))
	}
	if bytes.Count(pdf, []byte("/TrimBox")) != 2 || bytes.Count(pdf, []byte("/BleedBox")) != 2 {
		t.Fatal("missing boxes")
	}
	ctx, err := api.ReadContext(bytes.NewReader(pdf), model.NewDefaultConfiguration())
	if err != nil {
		t.Fatal(err)
	}
	if err = ctx.EnsurePageCount(); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 2; i++ {
		page, _, attr, err := ctx.PageDict(i, false)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(attr.MediaBox.Width()*25.4/72-216) > .01 || math.Abs(attr.MediaBox.Height()*25.4/72-303) > .01 || page["TrimBox"] == nil || page["BleedBox"] == nil {
			t.Fatal("incorrect sheet geometry")
		}
	}
	d.Pages[0].Elements[0].Width = 1
	d.Pages[0].Elements[0].Height = 1
	html, err = RenderHTML(d, map[string]resolved{d.Pages[1].Elements[0].ID: {Key: file.Key, MIME: file.MIME, SHA: file.SHA256}}, store)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = (Chromium{Path: path}).Render(context.Background(), html, d); err != NotReady {
		t.Fatalf("expected overflow error, got %v", err)
	}
}

func TestBleedFrame(t *testing.T) {
	d := testDocument()
	e := Element{X: 0, Y: 0, Width: 210, Height: 50, Cover: true}
	f := printFrame(d, e)
	if f.Width != 216 || f.Height != 53 || f.X != 0 || f.Y != 0 {
		t.Fatal(f)
	}
	e.Cover = false
	if f = printFrame(d, e); f.X != 3 || f.Y != 3 || f.Width != 210 || f.Height != 50 {
		t.Fatal(f)
	}
	d.Pages[0].Elements[0].Text = "  "
	if validate(d) == nil {
		t.Fatal("blank text accepted")
	}
}

func TestPrintProof(t *testing.T) {
	path := os.Getenv("PRESSDESK_TEST_CHROMIUM")
	if path == "" {
		t.Skip("requires a local Chromium executable")
	}
	d := testDocument()
	d.Pages = d.Pages[:1]
	d.Pages[0].Elements = []Element{}
	add := func(x, y, w, h, pt int, text, align string, bold bool) {
		e := Element{ID: fmt.Sprintf("10000000-0000-4000-8000-%012d", len(d.Pages[0].Elements)+1), Kind: "text", X: x, Y: y, Width: w, Height: h, FontSize: pt, Text: text, Align: align, Bold: bold}
		if pt == 0 {
			e.Kind = "line"
		}
		d.Pages[0].Elements = append(d.Pages[0].Elements, e)
	}
	add(15, 14, 180, 8, 11, "PRESSDESK     /     КОНТРОЛЬНАЯ ПОЛОСА                                      01", "", true)
	add(15, 25, 180, 1, 0, "", "", false)
	add(15, 34, 180, 24, 44, "Городская среда", "center", true)
	add(15, 62, 180, 10, 14, "Тест печати   •   Кириллица   •   Формат A4", "center", false)
	add(15, 78, 180, 1, 0, "", "", false)
	add(15, 88, 85, 12, 17, "Границы обрезки", "", true)
	add(110, 88, 85, 12, 17, "Проверка текста", "", true)
	add(15, 103, 85, 50, 12, "Размер после обрезки — 210 × 297 мм. Вылеты по 3 мм с каждой стороны. Полный размер страницы PDF — 216 × 303 мм.", "", false)
	add(110, 103, 85, 50, 12, "Проверьте различимость букв Ё, Й, Щ, цифр 0 и 8, кавычек «ёлочки», знаков № и ₽. Сравните насыщенность шрифтов.", "", false)
	for i, size := range []int{8, 10, 12, 14, 18, 24} {
		add(15, 153+16*i, 180, 15, size, fmt.Sprintf("%d пт     Съешь ещё этих мягких булок", size), "", false)
	}
	add(15, 260, 100, 1, 0, "", "", false)
	add(15, 266, 180, 15, 10, "Контрольная линия 100 мм. Печатать в масштабе 100 %.", "", false)
	html, err := RenderHTML(d, nil, media.Store{})
	if err != nil {
		t.Fatal(err)
	}
	pdf, _, err := (Chromium{Path: path}).Render(context.Background(), html, d)
	if err != nil {
		t.Fatal(err)
	}
	if dest := os.Getenv("PRESSDESK_TEST_PROOF"); dest != "" {
		if err = os.WriteFile(dest, pdf, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDesignProof(t *testing.T) {
	d := testDocument()
	d.Design = &Design{Ink: "#122233", Accent: "#AB1234", Columns: 2, Masters: []Master{{Header: "Front"}, {Header: "Inside"}, {Header: "Last {page}/{pages} {issue} {date}"}}}
	d.Number = "N17"
	d.Date = "2026-03-01"
	d.TotalPages = 8
	d.ProofPage = 8
	d.Pages = d.Pages[:1]
	html, err := RenderHTML(d, nil, media.Store{})
	if err != nil || !bytes.Contains(html, []byte("Last 8/8 N17 01.03.2026")) || bytes.Contains(html, []byte("Front")) {
		t.Fatal("wrong master", err)
	}
	d.Design.Accent = "red;display:none"
	if _, err = RenderHTML(d, nil, media.Store{}); err == nil {
		t.Fatal("unsafe colour")
	}
	for _, flag := range []byte{2, 1} {
		var a [10]byte
		a[8] = flag
		if embeddable(a[:]) {
			t.Fatal("restricted embedding")
		}
	}
}

func TestArtworkRequiresExplicitBackground(t *testing.T) {
	d := testDocument()
	d.Pages[1].Elements = []Element{}
	d.Pages[1].Artwork = true
	if validate(d) == nil {
		t.Fatal("empty artwork without background accepted")
	}
	d.Design = &Design{Masters: []Master{{}, {}, {Background: "image"}}}
	if validate(d) != nil || len(problems(d, nil)) != 0 {
		t.Fatal("ready artwork rejected")
	}
	d.Pages[1].Master = "none"
	if validate(d) == nil {
		t.Fatal("disabled background accepted")
	}
	d.Pages[1].Master = "last"
	d.Pages[1].Artwork = false
	if len(problems(d, nil)) == 0 {
		t.Fatal("background silently marked as complete")
	}
}

func TestImportedLayout(t *testing.T) {
	d := testDocument()
	e := &d.Pages[0].Elements[0]
	e.Kind = "ad"
	e.AppearanceID = "20000000-0000-4000-8000-000000000001"
	const picture = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
	img := Element{ID: "30000000-0000-4000-8000-000000000001", Kind: "image", Width: d.Width, Height: d.Height, Picture: picture, Backdrop: true}
	d.Pages[1].Elements = append([]Element{img}, d.Pages[1].Elements...)
	if err := validate(d); err != nil {
		t.Fatal(err)
	}
	if issues := problems(d, []Ad{{ID: e.AppearanceID, Width: e.Width, Height: e.Height}}); len(issues) > 0 {
		t.Fatal(issues)
	}
	html, err := RenderHTML(d, map[string]resolved{e.ID: {Text: "Original"}}, media.Store{})
	if err != nil || bytes.Contains(html, []byte("Original")) || !bytes.Contains(html, []byte("&lt;script&gt;")) || !strings.Contains(stdhtml.UnescapeString(string(html)), picture) {
		t.Fatal("missing imported content", err, string(html))
	}
	e.Picture = picture
	if validate(d) == nil {
		t.Fatal("mixed ad content")
	}
	e.Text = ""
	e.FontSize = 0
	if err := validate(d); err != nil {
		t.Fatal(err)
	}
	e.Picture = "https://example.org/ad.jpg"
	if validate(d) == nil {
		t.Fatal("external image")
	}
}
