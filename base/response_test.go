package base

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	testReadToken  = "read-token-0123456789"
	testWriteToken = "write-token-9876543210"
)

func echoTokenServer(t *testing.T, status int, header, body string) *Client {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if header != "" {
			w.Header().Set(HeaderErrorMessage, header)
		}

		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	c := NewClient(srv.URL)
	c.ReadToken = testReadToken
	c.WriteToken = testWriteToken

	return c
}

func assertNoToken(t *testing.T, err error) {
	t.Helper()

	if err == nil {
		t.Fatal("expected an error")
	}

	if strings.Contains(err.Error(), testReadToken) || strings.Contains(err.Error(), testWriteToken) {
		t.Errorf("error leaks a token: %v", err)
	}
}

func TestErrors_doNotLeakTokens(t *testing.T) {
	c := echoTokenServer(t, http.StatusForbidden, "", "invalid token "+testWriteToken+" / "+testReadToken)
	gts := NewGTS("a")
	gts.Values.Add(time.Unix(1, 0), 1)

	err := c.Update(GTSList{gts})
	assertNoToken(t, err)

	if !strings.Contains(err.Error(), "invalid token "+redacted) {
		t.Errorf("Update() error = %v", err)
	}

	_, err = c.Meta(GTSList{gts})
	assertNoToken(t, err)

	_, err = c.Find(WildCardSelector)
	assertNoToken(t, err)

	_, err = c.Fetch(WildCardSelector, time.Unix(0, 0), time.Unix(1, 0))
	assertNoToken(t, err)

	_, err = c.Delete(WildCardSelector, time.Time{}, time.Time{})
	assertNoToken(t, err)
}

func TestExec_errorHeaderWithoutToken(t *testing.T) {
	c := echoTokenServer(t, http.StatusInternalServerError, "Exception at '"+testReadToken+"' FETCH", "")

	_, err := c.Exec(context.Background(), "'"+testReadToken+"' FETCH")
	assertNoToken(t, err)

	if !strings.Contains(err.Error(), "Exception at '"+redacted+"' FETCH") {
		t.Errorf("Exec() error = %v", err)
	}
}

func TestErrors_bodyIsBounded(t *testing.T) {
	c := echoTokenServer(t, http.StatusBadGateway, "", strings.Repeat("x", 1<<20))

	_, err := c.Find(WildCardSelector)
	if err == nil || len(err.Error()) > maxErrorBody {
		t.Errorf("Find() error length = %d, want <= %d", len(err.Error()), maxErrorBody)
	}
}

func TestErrors_emptyBodyGivesStatus(t *testing.T) {
	c := echoTokenServer(t, http.StatusServiceUnavailable, "", "")

	_, err := c.Find(WildCardSelector)
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Errorf("Find() error = %v, want the status", err)
	}
}
