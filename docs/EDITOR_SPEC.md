# PressDesk — Newspaper Page Editor Specification

> **Implementation status.** The current editor implements a subset of this specification: a single-page-at-a-time workspace with page navigation, integer-millimetre geometry, add/select/move/resize (ad frames keep booked dimensions), plain text boxes, rectangles, lines, linked advertisement frames with optional image attachment, manual versioned save with optimistic concurrency, undo/redo and layout validation. Rich-text formatting, standalone image elements, guides/rulers/grid/snapping, multi-select, grouping, layer reordering, lock/hide, autosave, templates and warning overrides with reasons remain planned work (see `ROADMAP.md`).

## 1. Technical approach

Build a purpose-built page editor in Vue 3. Render the page as HTML/CSS using physical units (millimetres) and absolute-positioned elements. The current text boxes are plain text; rich-text editing (for example Tiptap) is planned and must remain an adapter over the canonical schema. Use pointer events for selection, dragging, resizing and snapping.

Do not use a screenshot or canvas bitmap as the source of truth. Do not persist Fabric/Konva internal JSON. The PressDesk layout schema is canonical.

## 2. Coordinate system

- Persist page dimensions and object geometry in integer millimetres.
- Persist `x`, `y`, `width`, `height` as integer millimetre values; pointer operations round to whole millimetres.
- Origin is the top-left corner of the page's trim box.
- Bleed and margins are stored separately in millimetres.
- Convert mm to CSS pixels only for on-screen rendering using the editor zoom/container scale.
- Print rendering uses the same physical dimensions without editor zoom.
- Rounding must not accumulate during repeated drag/resize operations.

## 3. Canonical document shape

The schema is versioned and validated on the server (`backend/internal/layouts/model.go`). Unknown schema versions and unknown fields are rejected, never silently overwritten. Current limits: schema version 1, page dimensions 50–2000 mm, margin such that `2 * margin < min(width, height)`, bleed 0–30 mm, 1–1000 pages numbered 1..N, at most 200 elements per page, unique UUID element IDs, text up to 8000 characters and font size 6–96 pt, and every element fully inside the page.

Example:

```json
{
  "schemaVersion": 1,
  "width": 210,
  "height": 297,
  "margin": 10,
  "bleed": 3,
  "pages": [
    {
      "number": 1,
      "elements": [
        {
          "id": "0b6f7e62-6f37-4a0e-9d0a-2f7b2a3c4d5e",
          "kind": "ad",
          "x": 10,
          "y": 10,
          "width": 80,
          "height": 60,
          "appearanceId": "5c2a9e18-6a0f-4a4e-9b0e-2e1a7c3d4f60",
          "attachmentId": "8f1d2c3b-4a59-4e6f-8a7b-9c0d1e2f3a4b"
        },
        {
          "id": "1c2d3e4f-5a6b-4c7d-8e9f-0a1b2c3d4e5f",
          "kind": "text",
          "x": 100,
          "y": 10,
          "width": 100,
          "height": 30,
          "text": "Заголовок материала",
          "fontSize": 18
        }
      ]
    }
  ]
}
```

`kind` is one of `text`, `rectangle`, `line` or `ad`. `text` requires non-empty `text` and `fontSize`; `rectangle` and `line` carry geometry only; `ad` requires an `appearanceId` and optional image `attachmentId`. `attachmentId` may only reference an image attachment belonging to that scheduled appearance. Advertisement frames must match the booked block dimensions to pass layout validation. The illustrative rich-text shape from earlier drafts (`type`, `xMm`, nested `page`, Tiptap JSON content) is not the persisted schema; any future rich-text extension must bump the schema version and be documented here.

## 4. Editor interaction requirements

- Select one or multiple elements.
- Drag elements with pointer capture.
- Resize using handles with min/max constraints.
- Snap to page edges, margins, columns, guides and other object edges.
- Add/remove guides.
- Toggle grid and rulers.
- Zoom in/out, fit page and fit width.
- Reorder layers; lock/hide elements.
- Copy/paste/duplicate.
- Group/ungroup where implemented.
- Undo/redo using document commands or immutable snapshots, not arbitrary DOM snapshots.
- Keyboard shortcuts for common operations.
- Keep keyboard focus and accessibility usable.

## 5. Advertisement placement

The editor's "available ads" panel lists AdPublication records assigned to the current issue and not yet placed.

Dragging an ad to the page creates a LayoutElement that references the AdPublication. It does not create another booking.

A placed ad frame must:
- Display the correct ad content and selected block dimensions.
- Preserve the scheduled-publication link.
- Warn if the frame size differs from the booked block size.
- Be uniquely linked within the issue layout.
- Allow permitted overrides only with a reason and audit record.

Removing an ad frame from a draft layout should return the AdPublication to the available list. It must not cancel the booking. Removing from an approved/locked layout requires an explicit workflow action.

## 6. Text and image elements

Text uses Tiptap JSON as structured content. The renderer must support the agreed subset of formatting consistently. Do not store arbitrary executable HTML.

Images reference MediaFile IDs, not raw filesystem paths or unrestricted URLs.

## 7. Save and concurrency

- The current editor saves on explicit action; debounced autosave is planned.
- Explicit save status: saving, saved, offline/error, conflict.
- Save with a document version/ETag.
- On HTTP 409, do not overwrite the remote version. Offer reload/compare/reapply workflow.
- Persist immutable snapshots when a layout is approved or exported.
- Restore creates a new draft version; it does not mutate historical versions.

## 8. Validation

Run validation before approval/export. Separate errors from warnings. The current server reports blocking problems (`NO_LAYOUT`, `EMPTY_PAGE`, `AD_MISSING`, `AD_SIZE`, `OVERLAP`, `AD_UNAVAILABLE`); warning overrides with a recorded reason are planned. Validate:
- Page bounds and bleed.
- Duplicate AdPublication references.
- Missing scheduled publications.
- Booked block size mismatch.
- Overlaps.
- Text overflow (renderer check).
- Missing media and fonts.
- Image effective resolution when source dimensions are known.
- Unsupported object/schema version.

## 9. Print rendering

Use a separate print route/template. It must render from a saved immutable layout version.

- `@page` size uses exact page dimensions.
- Set margins explicitly to zero when page geometry is already represented in the document.
- Use `break-after: page` between pages.
- Disable editor controls, selection outlines, guides and page shadows.
- Wait for fonts and images.
- Fail with a useful error if required assets are unavailable.
- Use Chromium's PDF print operation through the Go renderer coordinator.
- Store renderer version and export settings with the output.

Do not claim PDF/X, CMYK or ICC compliance in the initial release.
