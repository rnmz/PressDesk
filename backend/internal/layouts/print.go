package layouts

import (
	"bytes"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"math"
	"pressdesk/internal/media"
)

func init() { model.ConfigPath = "disable" }

func printFrame(d Document, e Element) Element {
	b := d.Bleed
	x, y := e.X, e.Y
	e.X += b
	e.Y += b
	if e.Cover {
		if x+e.Width == d.Width {
			e.Width += b
		}
		if y+e.Height == d.Height {
			e.Height += b
		}
		if x == 0 {
			e.X = 0
			e.Width += b
		}
		if y == 0 {
			e.Y = 0
			e.Height += b
		}
	}
	return e
}

// Process only the local Chromium output. Never rewrite a customer's attachment.
func printBoxes(raw []byte, d Document) ([]byte, error) {
	conf := model.NewDefaultConfiguration()
	conf.WriteObjectStream = false
	conf.WriteXRefStream = false
	ctx, err := api.ReadContext(bytes.NewReader(raw), conf)
	if err != nil {
		return nil, err
	}
	if err = ctx.EnsurePageCount(); err != nil {
		return nil, err
	}
	if ctx.PageCount != len(d.Pages) {
		return nil, NotReady
	}
	const pt = 72.0 / 25.4
	w, h, b := float64(d.Width+2*d.Bleed)*pt, float64(d.Height+2*d.Bleed)*pt, float64(d.Bleed)*pt
	for i := 1; i <= ctx.PageCount; i++ {
		page, _, attr, err := ctx.PageDict(i, false)
		if err != nil {
			return nil, err
		}
		if attr.MediaBox == nil || math.Abs(attr.MediaBox.Width()-w) > 2 || math.Abs(attr.MediaBox.Height()-h) > 2 {
			return nil, NotReady
		}
		for _, key := range []string{"MediaBox", "CropBox", "BleedBox"} {
			page[key] = types.NewNumberArray(0, 0, w, h)
		}
		page["TrimBox"] = types.NewNumberArray(b, b, w-b, h-b)
	}
	var buf bytes.Buffer
	if err = api.WriteContext(ctx, &buf); err != nil {
		return nil, err
	}
	if int64(buf.Len()) > media.MaxPDFBytes {
		return nil, NotReady
	}
	return buf.Bytes(), nil
}
