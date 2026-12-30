package layouts

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"html/template"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"pressdesk/internal/media"
)

type printElement struct {
	Element
	Content string
	Image   template.URL
}
type printPage struct {
	Elements       []printElement
	Master         int
	Header, Footer string
	Logo, Styled   bool
}
type printDocument struct {
	Width, Height int
	Pages         []printPage
	DesignCSS     template.CSS
}

var printTemplate = template.Must(template.New("print").Parse(`<!doctype html>
<html><head><title>PressDesk</title><meta charset="utf-8"><style>
@page { size: {{.Width}}mm {{.Height}}mm; margin: 0 }
* { box-sizing: border-box; -webkit-print-color-adjust:exact; print-color-adjust:exact }
html,body { margin:0; padding:0; background:white }
.page { position:relative; width:{{.Width}}mm; height:{{.Height}}mm; overflow:hidden; break-after:page }
.page:last-of-type { break-after:auto }
.element { position:absolute; overflow:hidden }
.content { width:100%; height:100%; white-space:pre-wrap; overflow-wrap:anywhere; font-family:Arial,"DejaVu Sans",sans-serif; line-height:1.2 }
.content img { width:100%; height:100%; object-fit:contain; display:block }
.rectangle { border:0.3mm solid black }
.line { background:black }
</style></head><body>
{{if .DesignCSS}}<style>{{.DesignCSS}}</style>{{end}}
{{range .Pages}}<section class="page">{{if .Styled}}<div class="paper paper{{.Master}}"></div>
<div class="running head">{{if .Logo}}<i></i>{{end}}<span>{{.Header}}</span></div>
<div class="running foot"><span>{{.Footer}}</span></div>{{end}}{{range .Elements}}
<div class="element {{.Kind}}{{if .Accent}} accent{{end}}" style="left:{{.X}}mm;top:{{.Y}}mm;width:{{.Width}}mm;height:{{.Height}}mm">
{{if or (eq .Kind "image") (eq .Kind "text") (eq .Kind "ad")}}<div class="content" style="font-size:{{if .FontSize}}{{.FontSize}}{{else}}10{{end}}pt;{{if .Bold}}font-weight:bold;{{end}}{{if .Align}}text-align:{{.Align}};{{end}}">{{if .Image}}<img {{if .Cover}}style="object-fit:cover"{{end}} src="{{.Image}}" alt="">{{else}}{{.Content}}{{end}}</div>{{end}}
</div>{{end}}</section>{{end}}
<script>
window.addEventListener("load", async () => {
  try {
    await Promise.all(Array.from(document.fonts, font=>font.load()));
    await document.fonts.ready;
    // --dump-dom can finish while decode() is pending. Force a synchronous
    // raster read after load so broken images still fail preflight.
    const probe = document.createElement("canvas");
    probe.width = probe.height = 1;
    const ctx = probe.getContext("2d", {willReadFrequently:true});
    for (const image of document.images) {
      if (!image.complete || !image.naturalWidth) throw Error("Image failed");
      ctx.drawImage(image, 0, 0, 1, 1);
      ctx.getImageData(0, 0, 1, 1);
    }
    const overflow = Array.from(document.querySelectorAll(".content, .running span")).some(el =>
      el.scrollHeight > el.clientHeight + 1 || el.scrollWidth > el.clientWidth + 1);
    document.body.dataset.renderStatus = overflow ? "overflow" : "ready";
  } catch (_) { document.body.dataset.renderStatus = "error"; }
});
</script></body></html>`))

func RenderHTML(d Document, manifest map[string]resolved, store media.Store) ([]byte, error) {
	if err := validate(d); err != nil {
		return nil, err
	}
	out := printDocument{Width: d.Width + 2*d.Bleed, Height: d.Height + 2*d.Bleed}
	if d.Design != nil {
		if !d.Design.valid() {
			return nil, NotReady
		}
		out.DesignCSS = designCSS(d)
	}
	var total int64
	for _, p := range d.Pages {
		page := printPage{}
		if d.Design != nil {
			actual := p
			count := len(d.Pages)
			if d.ProofPage > 0 {
				actual.Number = d.ProofPage
				count = d.TotalPages
			}
			index := masterIndex(actual, count)
			if index >= 0 {
				m := d.Design.Masters[index]
				page.Styled = true
				page.Master = index
				if !p.Artwork {
					page.Logo = m.Logo && d.Design.Logo != ""
					page.Header = expand(m.Header, d, actual.Number, count)
					page.Footer = expand(m.Footer, d, actual.Number, count)
				}
			}
		}
		for _, e := range p.Elements {
			item := printElement{Element: printFrame(d, e), Content: e.Text}
			if e.Picture != "" {
				if !validPicture(e.Picture) {
					return nil, NotReady
				}
				item.Image = template.URL(e.Picture)
			}
			if e.Kind == "ad" {
				r, ok := manifest[e.ID]
				if !ok {
					return nil, NotReady
				}
				if e.Text == "" {
					item.Content = r.Text
				}
				if r.Key != "" {
					if r.MIME != "image/jpeg" && r.MIME != "image/png" && r.MIME != "image/webp" {
						return nil, NotReady
					}
					f, err := store.Open(r.Key)
					if err != nil {
						return nil, NotReady
					}
					data, err := io.ReadAll(io.LimitReader(f, media.MaxBytes+1))
					f.Close()
					if err != nil || int64(len(data)) > media.MaxBytes {
						return nil, NotReady
					}
					total += int64(len(data))
					if total > 40<<20 {
						return nil, NotReady
					}
					sum := sha256.Sum256(data)
					if hex.EncodeToString(sum[:]) != r.SHA {
						return nil, NotReady
					}
					item.Image = template.URL("data:" + r.MIME + ";base64," + base64.StdEncoding.EncodeToString(data))
				}
			}
			page.Elements = append(page.Elements, item)
		}
		out.Pages = append(out.Pages, page)
	}
	var buf bytes.Buffer
	if err := printTemplate.Execute(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type Chromium struct{ Path string }

var renderSlot = make(chan struct{}, 1)
var pdfPage = regexp.MustCompile(`/Type\s*/Page\b`)
var readyBody = regexp.MustCompile(`(?is)<body\b[^>]*\bdata-render-status\s*=\s*"ready"`)

func countPDFPages(pdf []byte) int { return len(pdfPage.FindAllIndex(pdf, -1)) }

// renderReady checks the status attribute on the body element, not text content.
func renderReady(dom []byte) bool { return readyBody.Match(dom) }

func (c Chromium) executable() string {
	if c.Path != "" {
		if filepath.IsAbs(c.Path) {
			if info, e := os.Stat(c.Path); e == nil && info.Mode().IsRegular() {
				return c.Path
			}
		}
		return ""
	}
	candidates := []string{"chromium", "chromium-browser", "google-chrome", "msedge", "chrome"}
	if runtime.GOOS == "windows" {
		for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")} {
			if base == "" {
				continue
			}
			for _, sub := range []string{"Google/Chrome/Application/chrome.exe", "Microsoft/Edge/Application/msedge.exe"} {
				p := filepath.Join(base, filepath.FromSlash(sub))
				if info, e := os.Stat(p); e == nil && info.Mode().IsRegular() {
					return p
				}
			}
		}
	}
	if runtime.GOOS == "darwin" {
		p := "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
		if _, e := os.Stat(p); e == nil {
			return p
		}
	}
	for _, name := range candidates {
		if p, e := exec.LookPath(name); e == nil {
			return p
		}
	}
	return ""
}

type prefixWriter struct{ bytes.Buffer }

func (w *prefixWriter) Write(p []byte) (int, error) {
	n := len(p)
	if left := 8192 - w.Len(); left > 0 {
		if len(p) > left {
			p = p[:left]
		}
		_, _ = w.Buffer.Write(p)
	}
	return n, nil
}

func (c Chromium) Render(parent context.Context, html []byte, d Document) ([]byte, string, error) {
	exe := c.executable()
	if exe == "" {
		return nil, "", RendererUnavailable
	}
	ctx, cancel := context.WithTimeout(parent, 90*time.Second)
	defer cancel()
	select {
	case renderSlot <- struct{}{}:
		defer func() { <-renderSlot }()
	case <-ctx.Done():
		return nil, "", RendererUnavailable
	}
	dir, err := os.MkdirTemp("", "pressdesk-render-")
	if err != nil {
		return nil, "", RendererUnavailable
	}
	defer os.RemoveAll(dir)
	source := filepath.Join(dir, "issue.html")
	target := filepath.Join(dir, "issue.pdf")
	if err = os.WriteFile(source, html, 0600); err != nil {
		return nil, "", RendererUnavailable
	}
	path := filepath.ToSlash(source)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	uri := (&url.URL{Scheme: "file", Path: path}).String()
	args := []string{"--headless", "--disable-gpu", "--no-first-run", "--no-default-browser-check",
		"--disable-background-networking", "--disable-extensions", "--disable-sync",
		"--host-resolver-rules=MAP * ~NOTFOUND", "--user-data-dir=" + filepath.Join(dir, "profile"),
		"--virtual-time-budget=10000"}
	check := exec.CommandContext(ctx, exe, append(append([]string{}, args...), "--dump-dom", uri)...)
	var prefix prefixWriter
	check.Stdout = &prefix
	check.Stderr = io.Discard
	if err = check.Run(); err != nil {
		return nil, "", RendererUnavailable
	}
	if !renderReady(prefix.Bytes()) {
		if !bytes.Contains(prefix.Bytes(), []byte("data-render-status=")) {
			return nil, "", RendererUnavailable
		}
		return nil, "", NotReady
	}
	print := exec.CommandContext(ctx, exe, append(append([]string{}, args...), "--no-pdf-header-footer", "--print-to-pdf="+target, uri)...)
	print.Stdout = io.Discard
	print.Stderr = io.Discard
	if err = print.Run(); err != nil {
		return nil, "", RendererUnavailable
	}
	f, err := os.Open(target)
	if err != nil {
		return nil, "", RendererUnavailable
	}
	defer f.Close()
	pdf, err := io.ReadAll(io.LimitReader(f, media.MaxPDFBytes+1))
	if err != nil || int64(len(pdf)) > media.MaxPDFBytes || len(pdf) < 5 || !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		return nil, "", RendererUnavailable
	}
	pdf, err = printBoxes(pdf, d)
	if err != nil {
		return nil, "", RendererUnavailable
	}
	return pdf, fmt.Sprintf("chromium-cli/2 (%s)", filepath.Base(exe)), nil
}

// Only validated hex colours, base64 assets and integer dimensions enter CSS.
// Place assets once after the body tag so the readiness marker stays in the prefix.
func designCSS(d Document) template.CSS {
	x := d.Design
	var css strings.Builder
	if x.Font != "" {
		fmt.Fprintf(&css, "@font-face{font-family:PressCustom;src:url(data:font/ttf;base64,%s)}.content,.running{font-family:PressCustom,Arial,sans-serif}", x.Font)
	}
	band := max(6, d.Margin-2)
	fmt.Fprintf(&css, `.element{color:%s}.accent,.running{color:%s}.rectangle{border-color:currentColor}.line{background:currentColor}
 .paper{position:absolute;inset:0;background-size:100%% 100%%}
 .running{display:flex;align-items:center;position:absolute;left:%dmm;right:%dmm;height:%dmm;font-size:9pt;line-height:1.15;font-family:PressCustom,Arial,"DejaVu Sans",sans-serif}
 .running span{white-space:nowrap;overflow:hidden;flex:1}
 .head{top:%dmm}.foot{bottom:%dmm;text-align:right}
 .running i{display:block;width:24%%;height:100%%;margin-right:2%%;background:left center/contain no-repeat}`, x.Ink, x.Accent, d.Bleed+d.Margin, d.Bleed+d.Margin, band, d.Bleed+1, d.Bleed+1)
	if x.Logo != "" {
		fmt.Fprintf(&css, ".running i{background-image:url(%s)}", x.Logo)
	}
	for i, m := range x.Masters {
		if m.Background != "" {
			fmt.Fprintf(&css, ".paper%d{background-image:url(%s)}", i, m.Background)
		}
	}
	return template.CSS(css.String())
}
