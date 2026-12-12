package media

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// ProbeResult is the subset of ffprobe output the pipeline uses.
type ProbeResult struct {
	DurationS     float64
	StartTimeS    float64
	FPS           float64
	Width         int // display width, rotation applied
	Height        int // display height, rotation applied
	Rotation      int // 0, 90, 180 or 270
	Codec         string
	ColorTransfer string // e.g. arib-std-b67 (HLG), smpte2084 (PQ), bt709
	HasAudio      bool   // a decodable audio track exists
	AudioStream   int    // ffprobe stream index of the audio track to use, -1 if none
}

// undecodableAudio lists codecs FFmpeg can name but not decode. Recent iPhones
// record spatial audio as an APAC track ahead of the stereo AAC track, so the
// first audio stream is not always one FFmpeg can read.
var undecodableAudio = map[string]bool{"": true, "none": true, "unknown": true, "apple_apac": true}

// IsHDR reports whether the transfer function is HLG or PQ, as on iPhone HDR video.
func (p *ProbeResult) IsHDR() bool {
	return p.ColorTransfer == "arib-std-b67" || p.ColorTransfer == "smpte2084"
}

type ffprobeOut struct {
	Streams []struct {
		Index         int               `json:"index"`
		CodecType     string            `json:"codec_type"`
		CodecName     string            `json:"codec_name"`
		Width         int               `json:"width"`
		Height        int               `json:"height"`
		AvgFrameRate  string            `json:"avg_frame_rate"`
		RFrameRate    string            `json:"r_frame_rate"`
		ColorTransfer string            `json:"color_transfer"`
		Tags          map[string]string `json:"tags"`
		Disposition   struct {
			Default int `json:"default"`
		} `json:"disposition"`
		SideDataList []struct {
			Rotation *float64 `json:"rotation"`
		} `json:"side_data_list"`
	} `json:"streams"`
	Format struct {
		Duration  string `json:"duration"`
		StartTime string `json:"start_time"`
	} `json:"format"`
}

// Probe runs ffprobe on path.
func Probe(ctx context.Context, ffprobe, path string) (*ProbeResult, error) {
	out, err := Run(ctx, ffprobe, "-v", "error", "-print_format", "json", "-show_format", "-show_streams", path)
	if err != nil {
		return nil, err
	}
	return parseProbe(out)
}

func parseProbe(data []byte) (*ProbeResult, error) {
	var o ffprobeOut
	if err := json.Unmarshal(data, &o); err != nil {
		return nil, fmt.Errorf("parse ffprobe json: %w", err)
	}
	r := &ProbeResult{
		DurationS:   atof(o.Format.Duration),
		StartTimeS:  atof(o.Format.StartTime),
		AudioStream: -1,
	}
	foundVideo, defaultAudio := false, false
	for _, s := range o.Streams {
		switch s.CodecType {
		case "audio":
			// First decodable track, replaced by a later one only if that is
			// the default track and the current pick is not.
			if undecodableAudio[s.CodecName] || defaultAudio {
				continue
			}
			if r.AudioStream < 0 || s.Disposition.Default == 1 {
				r.AudioStream = s.Index
				defaultAudio = s.Disposition.Default == 1
			}
		case "video":
			if foundVideo || s.CodecName == "mjpeg" || s.CodecName == "png" { // skip cover art
				continue
			}
			foundVideo = true
			r.Codec = s.CodecName
			r.ColorTransfer = s.ColorTransfer
			r.FPS = rate(s.AvgFrameRate)
			if r.FPS == 0 {
				r.FPS = rate(s.RFrameRate)
			}
			rot := 0.0
			if v, ok := s.Tags["rotate"]; ok {
				rot = atof(v)
			}
			for _, sd := range s.SideDataList {
				if sd.Rotation != nil {
					rot = *sd.Rotation
				}
			}
			r.Rotation = normRotation(rot)
			r.Width, r.Height = s.Width, s.Height
			if r.Rotation == 90 || r.Rotation == 270 {
				r.Width, r.Height = s.Height, s.Width
			}
		}
	}
	if !foundVideo {
		return nil, fmt.Errorf("no video stream")
	}
	r.HasAudio = r.AudioStream >= 0
	return r, nil
}

func normRotation(deg float64) int {
	d := int(deg) % 360
	if d < 0 {
		d += 360
	}
	// Snap to the nearest quarter turn.
	return ((d + 45) / 90 * 90) % 360
}

func rate(s string) float64 {
	num, den, ok := strings.Cut(s, "/")
	if !ok {
		return atof(s)
	}
	n, d := atof(num), atof(den)
	if d == 0 {
		return 0
	}
	return n / d
}

func atof(s string) float64 {
	f, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return f
}
