package photos

import "testing"

func TestParseQuery(t *testing.T) {
	out := `[
	 {"uuid":"A1B2","original_filename":"IMG_0001.HEIC","date":"2026-02-14T10:03:22.123000+01:00",
	  "latitude":45.4479,"longitude":6.9806,"ismovie":false,"hasadjustments":true,"width":4032,"height":3024,
	  "albums":["Maps & Sky"],"unknown_future_field":{"x":1}},
	 {"uuid":"C3D4","original_filename":"IMG_0002.MOV","date":"2026-02-14T11:00:00+01:00",
	  "latitude":null,"longitude":null,"ismovie":true}
	]`
	recs, err := ParseQuery([]byte(out))
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 {
		t.Fatalf("got %d records", len(recs))
	}
	a, b := recs[0], recs[1]
	if a.UUID != "A1B2" || a.Latitude == nil || *a.Latitude != 45.4479 || !a.HasAdjustments || a.Width != 4032 || a.IsMovie {
		t.Errorf("first record = %+v", a)
	}
	if !b.IsMovie || b.Latitude != nil || b.Longitude != nil {
		t.Errorf("second record = %+v", b)
	}
	if len(a.Raw) == 0 {
		t.Error("raw JSON not kept")
	}
}

func TestParseQueryEmpty(t *testing.T) {
	for _, in := range []string{"", "  \n", "[]"} {
		recs, err := ParseQuery([]byte(in))
		if err != nil || len(recs) != 0 {
			t.Errorf("ParseQuery(%q) = %v, %v", in, recs, err)
		}
	}
}

func TestParseQueryRejectsMissingUUID(t *testing.T) {
	if _, err := ParseQuery([]byte(`[{"original_filename":"x"}]`)); err == nil {
		t.Fatal("want error")
	}
}
