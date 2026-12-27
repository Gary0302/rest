package client

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/taybart/rest/request"
)

func TestHostHeader(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(r.Host))
	}))
	defer srv.Close()
	c, err := New(request.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	// cached, so hosts can't share a response
	for _, tt := range []struct {
		headers map[string]string
		want    string
	}{
		{nil, strings.TrimPrefix(srv.URL, "http://")},
		{map[string]string{"Host": "a.test"}, "a.test"},
		{map[string]string{"host": "b.test"}, "b.test"},
	} {
		res, err := c.Run(request.Request{Method: "GET", URL: srv.URL, Headers: tt.headers, CacheTTL: time.Minute})
		if err != nil {
			t.Fatal(err)
		}
		if string(res.Body) != tt.want {
			t.Errorf("%v: got host %q, want %q", tt.headers, res.Body, tt.want)
		}
	}
}
