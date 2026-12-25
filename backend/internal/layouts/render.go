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
type printPage struct{ Elements []printElement }
type printDocument struct {
	Width, Height int
	Pages         []printPage
}

var printTemplate = template.Must(template.New("print").Parse(`<!doctype html>
<html><head><meta charset="utf-8"><style>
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
{{range .Pages}}<section class="page">{{range .Elements}}
<div class="element {{.Kind}}" style="left:{{.X}}mm;top:{{.Y}}mm;width:{{.Width}}mm;height:{{.Height}}mm">
{{if or (eq .Kind "text") (eq .Kind "ad")}}<div class="content" style="font-size:{{if .FontSize}}{{.FontSize}}{{else}}10{{end}}pt">{{if .Image}}<img src="{{.Image}}" alt="">{{else}}{{.Content}}{{end}}</div>{{end}}
</div>{{end}}</section>{{end}}
<script>
window.addEventListener("load", async () => {
  try {
    await document.fonts.ready;
    await Promise.all(Array.from(document.images, image => image.decode()));
    const overflow = Array.from(document.querySelectorAll(".content")).some(el =>
      el.scrollHeight > el.clientHeight + 1 || el.scrollWidth > el.clientWidth + 1);
    document.body.dataset.renderStatus = overflow ? "overflow" : "ready";
  } catch (_) { document.body.dataset.renderStatus = "error"; }
});
</script></body></html>`))

func RenderHTML(d Document, manifest map[string]resolved, store media.Store) ([]byte, error) {
	if err := validate(d); err != nil {
		return nil, err
	}
	out := printDocument{Width: d.Width, Height: d.Height}
	var total int64
	for _, p := range d.Pages {
		page := printPage{}
		for _, e := range p.Elements {
			item := printElement{Element: e, Content: e.Text}
			if e.Kind == "ad" {
				r, ok := manifest[e.ID]
				if !ok {
					return nil, NotReady
				}
				item.Content = r.Text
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

func (c Chromium) Render(parent context.Context, html []byte) ([]byte, string, error) {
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
	return pdf, fmt.Sprintf("chromium-cli/1 (%s)", filepath.Base(exe)), nil
}
