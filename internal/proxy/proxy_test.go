package proxy

import (
	"slices"
	"strings"
	"testing"
)

func TestVideoArgsAudio(t *testing.T) {
	with := strings.Join(VideoArgs("in.mov", "out.mp4", "h264_videotoolbox", false, false, 2), " ")
	if !strings.Contains(with, "-map 0:v:0 -map 0:2 ") || !strings.Contains(with, "-c:a aac") {
		t.Errorf("want video plus source stream 2 encoded as AAC, got: %s", with)
	}

	silent := VideoArgs("in.mov", "out.mp4", "h264_videotoolbox", false, false, -1)
	maps := 0
	for i, a := range silent {
		if a == "-map" {
			maps++
			if silent[i+1] != "0:v:0" {
				t.Errorf("silent proxy maps %s", silent[i+1])
			}
		}
	}
	if maps != 1 || slices.Contains(silent, "-c:a") {
		t.Errorf("silent proxy should map only video and set no audio codec: %v", silent)
	}
	for _, args := range [][]string{silent, strings.Fields(with)} {
		if !slices.Contains(args, "-map_metadata") || args[len(args)-1] != "out.mp4" {
			t.Errorf("metadata stripping or output missing: %v", args)
		}
	}
}
