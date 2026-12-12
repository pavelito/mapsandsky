package media

import "testing"

// Shaped like ffprobe output for a portrait iPhone HDR clip.
const iphoneHDR = `{
 "streams": [
  {"index":0,"codec_type":"video","codec_name":"hevc","width":3840,"height":2160,
   "avg_frame_rate":"30000/1001","r_frame_rate":"30/1","color_transfer":"arib-std-b67",
   "side_data_list":[{"side_data_type":"Display Matrix","rotation":-90}]},
  {"index":1,"codec_type":"audio","codec_name":"aac"},
  {"index":2,"codec_type":"video","codec_name":"mjpeg","width":320,"height":240}
 ],
 "format":{"duration":"12.345000","start_time":"0.000000"}
}`

func TestParseProbe(t *testing.T) {
	p, err := parseProbe([]byte(iphoneHDR))
	if err != nil {
		t.Fatal(err)
	}
	if p.Width != 2160 || p.Height != 3840 {
		t.Errorf("display size = %dx%d, want 2160x3840", p.Width, p.Height)
	}
	if p.Rotation != 270 || !p.IsHDR() || !p.HasAudio || p.AudioStream != 1 || p.Codec != "hevc" {
		t.Errorf("got %+v", p)
	}
	if p.FPS < 29.96 || p.FPS > 29.98 || p.DurationS != 12.345 {
		t.Errorf("fps/duration = %v/%v", p.FPS, p.DurationS)
	}
}

func TestNormRotation(t *testing.T) {
	for in, want := range map[float64]int{0: 0, 90: 90, -90: 270, 180: 180, -180: 180, 270: 270, 89.9: 90, 360: 0} {
		if got := normRotation(in); got != want {
			t.Errorf("normRotation(%v) = %d, want %d", in, got, want)
		}
	}
}

func TestParseProbeNoVideo(t *testing.T) {
	if _, err := parseProbe([]byte(`{"streams":[{"codec_type":"audio"}],"format":{}}`)); err == nil {
		t.Fatal("want error for audio-only file")
	}
}

// Recent iPhones put a spatial-audio APAC track, which FFmpeg cannot decode,
// ahead of the default stereo AAC track (seen on real clips, December 2026).
const iphoneSpatialAudio = `{
 "streams": [
  {"index":0,"codec_type":"video","codec_name":"hevc","width":1920,"height":1080,
   "avg_frame_rate":"30/1","color_transfer":"arib-std-b67","disposition":{"default":1}},
  {"index":1,"codec_type":"audio","codec_name":"apple_apac","channels":5,"disposition":{"default":0}},
  {"index":2,"codec_type":"audio","codec_name":"aac","channels":2,"disposition":{"default":1}},
  {"index":3,"codec_type":"data","codec_name":"unknown","disposition":{"default":1}}
 ],
 "format":{"duration":"8.0","start_time":"0.000000"}
}`

func TestParseProbeAudioChoice(t *testing.T) {
	cases := []struct {
		name, json string
		want       int
	}{
		{"skips spatial APAC for stereo AAC", iphoneSpatialAudio, 2},
		{"only undecodable audio", `{"streams":[{"index":0,"codec_type":"video","codec_name":"hevc"},
			{"index":1,"codec_type":"audio","codec_name":"apple_apac"}],"format":{}}`, -1},
		{"no audio", `{"streams":[{"index":0,"codec_type":"video","codec_name":"h264"}],"format":{}}`, -1},
		{"prefers default track", `{"streams":[{"index":0,"codec_type":"video","codec_name":"h264"},
			{"index":1,"codec_type":"audio","codec_name":"aac","disposition":{"default":0}},
			{"index":2,"codec_type":"audio","codec_name":"aac","disposition":{"default":1}},
			{"index":3,"codec_type":"audio","codec_name":"aac","disposition":{"default":0}}],"format":{}}`, 2},
		{"first decodable when none is default", `{"streams":[{"index":0,"codec_type":"video","codec_name":"h264"},
			{"index":1,"codec_type":"audio","codec_name":"apple_apac"},
			{"index":2,"codec_type":"audio","codec_name":"pcm_s16le"},
			{"index":3,"codec_type":"audio","codec_name":"aac"}],"format":{}}`, 2},
	}
	for _, c := range cases {
		p, err := parseProbe([]byte(c.json))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if p.AudioStream != c.want || p.HasAudio != (c.want >= 0) {
			t.Errorf("%s: AudioStream=%d HasAudio=%v, want %d", c.name, p.AudioStream, p.HasAudio, c.want)
		}
	}
}
