package base

import "testing"

func TestGTS_Sensision_escapes(t *testing.T) {
	gts := NewGTSWithLabels("my metric{x}", Labels{
		"name":  "UA Hub, door=1 {a}",
		"path":  "100%",
		"ville": "Montréal",
		"plus":  "a+b",
	})
	gts.Values = [][]any{{1234, "it's\n50% café"}}

	want := "1234// my%20metric%7Bx%7D{name=UA%20Hub%2C%20door%3D1%20%7Ba%7D,path=100%25,plus=a+b,ville=Montr%C3%A9al} 'it%27s%0A50%25 caf%C3%A9'\n"
	if got := gts.Sensision(); got != want {
		t.Errorf("Sensision() = %q, want %q", got, want)
	}
}

func TestParseGTSFromString_unescapes(t *testing.T) {
	line := "1234// my%20metric{name=UA%20Hub%2C%20door%3D1,plus=a+b,ville=Montr%C3%A9al} 'it%27s%0A50%25'"

	gts, err := ParseGTSFromString(line)
	if err != nil {
		t.Fatalf("ParseGTSFromString() error = %v", err)
	}

	if gts.ClassName != "my metric" {
		t.Errorf("class = %q", gts.ClassName)
	}

	wantLabels := Labels{"name": "UA Hub, door=1", "plus": "a+b", "ville": "Montréal"}
	for k, v := range wantLabels {
		if gts.Labels[k] != v {
			t.Errorf("label %s = %q, want %q", k, gts.Labels[k], v)
		}
	}

	if got := gts.Values[0][4]; got != "it's\n50%" {
		t.Errorf("value = %q", got)
	}
}

func TestParseGTSFromString_invalidEscape(t *testing.T) {
	if _, err := ParseGTSFromString("1234// my.metric{a=%zz} 1"); err == nil {
		t.Error("expected an error on an invalid percent-encoding")
	}
}
