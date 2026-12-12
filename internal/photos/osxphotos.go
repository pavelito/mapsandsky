// Package photos reads the macOS Photos library through the osxphotos CLI.
// It never writes to the library: query is read-only and export copies files
// out to a staging directory.
package photos

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"mapsandsky/internal/media"
)

// Record is one item from `osxphotos query --json`. Only the fields the
// pipeline uses are typed; Raw keeps everything for provenance.
type Record struct {
	UUID             string
	OriginalFilename string
	Date             string // ISO 8601 with offset
	Latitude         *float64
	Longitude        *float64
	IsMovie          bool
	HasAdjustments   bool
	Width, Height    int
	Raw              json.RawMessage
}

// Library is the interface ingest depends on; Osxphotos implements it.
type Library interface {
	Query(ctx context.Context, album string) ([]Record, error)
	Export(ctx context.Context, dest string, uuids []string) error
}

// Osxphotos shells out to the osxphotos CLI.
type Osxphotos struct {
	Bin         string
	ExportFlags []string
	Timeout     time.Duration // per export batch; iCloud downloads can be slow
}

func (o *Osxphotos) Query(ctx context.Context, album string) ([]Record, error) {
	out, err := media.Run(ctx, o.Bin, "query", "--album", album, "--json")
	if err != nil {
		return nil, err
	}
	return ParseQuery(out)
}

func (o *Osxphotos) Export(ctx context.Context, dest string, uuids []string) error {
	if len(uuids) == 0 {
		return nil
	}
	timeout := o.Timeout
	if timeout == 0 {
		timeout = 30 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	args := []string{"export", dest}
	for _, u := range uuids {
		args = append(args, "--uuid", u)
	}
	args = append(args, o.ExportFlags...)
	_, err := media.Run(ctx, o.Bin, args...)
	return err
}

// ParseQuery decodes osxphotos JSON output. It tolerates an empty body
// (no matches) and unknown or missing fields.
func ParseQuery(data []byte) ([]Record, error) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil, nil
	}
	var raws []json.RawMessage
	if err := json.Unmarshal([]byte(trimmed), &raws); err != nil {
		return nil, fmt.Errorf("parse osxphotos query output: %w", err)
	}
	recs := make([]Record, 0, len(raws))
	for _, raw := range raws {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, fmt.Errorf("parse osxphotos record: %w", err)
		}
		r := Record{
			UUID:             str(m["uuid"]),
			OriginalFilename: str(m["original_filename"]),
			Date:             str(m["date"]),
			Latitude:         num(m["latitude"]),
			Longitude:        num(m["longitude"]),
			IsMovie:          boolean(m["ismovie"]),
			HasAdjustments:   boolean(m["hasadjustments"]),
			Raw:              raw,
		}
		if w := num(m["width"]); w != nil {
			r.Width = int(*w)
		}
		if h := num(m["height"]); h != nil {
			r.Height = int(*h)
		}
		if r.UUID == "" {
			return nil, fmt.Errorf("osxphotos record without uuid")
		}
		recs = append(recs, r)
	}
	return recs, nil
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func num(v any) *float64 {
	f, ok := v.(float64)
	if !ok {
		return nil
	}
	return &f
}

func boolean(v any) bool {
	b, _ := v.(bool)
	return b
}
