package layouts

import (
	"errors"
	"unicode/utf8"

	"pressdesk/internal/admin"
)

var (
	NotReady            = errors.New("LAYOUT_NOT_READY")
	RendererUnavailable = errors.New("RENDERER_UNAVAILABLE")
)

type Element struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	X            int    `json:"x"`
	Y            int    `json:"y"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	Text         string `json:"text,omitempty"`
	FontSize     int    `json:"fontSize,omitempty"`
	AppearanceID string `json:"appearanceId,omitempty"`
	AttachmentID string `json:"attachmentId,omitempty"`
}
type Page struct {
	Number   int       `json:"number"`
	Elements []Element `json:"elements"`
}
type Document struct {
	SchemaVersion int    `json:"schemaVersion"`
	Width         int    `json:"width"`
	Height        int    `json:"height"`
	Margin        int    `json:"margin"`
	Bleed         int    `json:"bleed"`
	Pages         []Page `json:"pages"`
}
type SaveInput struct {
	Version  int      `json:"version"`
	Document Document `json:"document"`
}
type ExportInput struct {
	Version int `json:"version"`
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
type Ad struct {
	ID          string       `json:"id"`
	Headline    string       `json:"headline"`
	Body        string       `json:"body"`
	Contacts    string       `json:"contacts"`
	Width       int          `json:"width"`
	Height      int          `json:"height"`
	Attachments []Attachment `json:"attachments"`
}
type Export struct {
	ID            string `json:"id"`
	LayoutVersion int    `json:"layoutVersion"`
	SHA256        string `json:"sha256"`
	Size          int64  `json:"size"`
	Pages         int    `json:"pages"`
	Renderer      string `json:"renderer"`
	Created       string `json:"created"`
	DownloadURL   string `json:"downloadUrl"`
}
type State struct {
	IssueLabel string   `json:"issueLabel"`
	Status     string   `json:"status"`
	Version    int      `json:"version"`
	Document   Document `json:"document"`
	Ads        []Ad     `json:"ads"`
	Problems   []string `json:"problems"`
	Exports    []Export `json:"exports"`
	Editable   bool     `json:"editable"`
}
type resolved struct {
	Text string `json:"text,omitempty"`
	Key  string `json:"key,omitempty"`
	MIME string `json:"mime,omitempty"`
	SHA  string `json:"sha,omitempty"`
}

func validate(d Document) error {
	if d.SchemaVersion != 1 || d.Width < 50 || d.Width > 2000 || d.Height < 50 || d.Height > 2000 ||
		d.Margin < 0 || 2*d.Margin >= d.Width || 2*d.Margin >= d.Height || d.Bleed < 0 || d.Bleed > 30 ||
		len(d.Pages) < 1 || len(d.Pages) > 1000 {
		return admin.Invalid
	}
	ids, ads := map[string]bool{}, map[string]bool{}
	for i, p := range d.Pages {
		if p.Number != i+1 || p.Elements == nil || len(p.Elements) > 200 {
			return admin.Invalid
		}
		for _, e := range p.Elements {
			if !admin.ValidID(e.ID) || ids[e.ID] || e.X < 0 || e.Y < 0 || e.Width < 1 || e.Height < 1 ||
				e.X > d.Width-e.Width || e.Y > d.Height-e.Height {
				return admin.Invalid
			}
			ids[e.ID] = true
			switch e.Kind {
			case "text":
				if e.Text == "" || utf8.RuneCountInString(e.Text) > 8000 || e.FontSize < 6 || e.FontSize > 96 || e.AppearanceID != "" || e.AttachmentID != "" {
					return admin.Invalid
				}
			case "rectangle", "line":
				if e.Text != "" || e.FontSize != 0 || e.AppearanceID != "" || e.AttachmentID != "" {
					return admin.Invalid
				}
			case "ad":
				if !admin.ValidID(e.AppearanceID) || ads[e.AppearanceID] || e.Text != "" || e.FontSize != 0 ||
					(e.AttachmentID != "" && !admin.ValidID(e.AttachmentID)) {
					return admin.Invalid
				}
				ads[e.AppearanceID] = true
			default:
				return admin.Invalid
			}
		}
	}
	return nil
}

func problems(d Document, ads []Ad) []string {
	out := []string{}
	placed := map[string]bool{}
	for _, p := range d.Pages {
		if len(p.Elements) == 0 {
			out = append(out, "EMPTY_PAGE")
		}
		for i, a := range p.Elements {
			if a.Kind == "ad" {
				placed[a.AppearanceID] = true
				for _, ad := range ads {
					if ad.ID == a.AppearanceID && (a.Width != ad.Width || a.Height != ad.Height) {
						out = append(out, "AD_SIZE")
					}
				}
			}
			for _, b := range p.Elements[i+1:] {
				if a.X < b.X+b.Width && b.X < a.X+a.Width && a.Y < b.Y+b.Height && b.Y < a.Y+a.Height {
					out = append(out, "OVERLAP")
				}
			}
		}
	}
	for _, ad := range ads {
		if !placed[ad.ID] {
			out = append(out, "AD_MISSING")
		}
	}
	return out
}
