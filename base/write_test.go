package base

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGTS_Sensision_labelsAreData(t *testing.T) {
	gts := NewGTSWithLabels("my.metric", Labels{
		"a": "=equals",
		"b": "~tilde",
		"c": "plain",
	})
	gts.Values = [][]any{{1234, 1}}

	want := "1234// my.metric{a=%3Dequals,b=~tilde,c=plain} 1\n"
	if got := gts.Sensision(); got != want {
		t.Errorf("Sensision() = %q, want %q", got, want)
	}
}

func TestNewSelector_keepsOperators(t *testing.T) {
	want := Selector("my.metric{a=exact,b~re.*}")
	if got := NewSelector("my.metric", Labels{"a": "exact", "b": "~re.*"}); got != want {
		t.Errorf("NewSelector() = %q, want %q", got, want)
	}
}

func TestClient_Meta_payload(t *testing.T) {
	var body string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
	}))
	defer srv.Close()

	gts := NewGTSWithLabels("my.metric", Labels{"host": "~a"})
	gts.Attributes = Attributes{"owner": "=me", "env": "prod"}

	c := NewClient(srv.URL)
	c.WriteToken = "write"

	if _, err := c.Meta(GTSList{gts}); err != nil {
		t.Fatalf("Meta() error = %v", err)
	}

	want := "my.metric{host=~a}{env=prod,owner=%3Dme}\n"
	if body != want {
		t.Errorf("Meta() payload = %q, want %q", body, want)
	}
}
