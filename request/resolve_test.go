package request_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/taybart/rest/request"
)

func TestResolverAddr(t *testing.T) {
	r, err := request.ParseResolver(map[string]string{
		"any.test":       "10.0.0.5",
		"Port.test:443":  "127.0.0.1:8443",
		"port.test":      "lb.internal:9000",
		"v6.test":        "::1",
		"v6port.test":    "[::1]:8443",
		"[fe80::1]:8080": "10.0.0.6",
	})
	if err != nil {
		t.Fatal(err)
	}
	for u, want := range map[string]string{
		"http://any.test/x":      "10.0.0.5:80",
		"https://ANY.test":       "10.0.0.5:443",
		"wss://any.test":         "10.0.0.5:443",
		"https://any.test:8443":  "10.0.0.5:8443",
		"https://port.test":      "127.0.0.1:8443",
		"http://port.test":       "lb.internal:9000",
		"http://v6.test":         "[::1]:80",
		"http://v6port.test":     "[::1]:8443",
		"http://[fe80::1]:8080/": "10.0.0.6:8080",
		"http://[fe80::1]:80/":   "",
		"http://sub.any.test/":   "",
	} {
		parsed, err := url.Parse(u)
		if err != nil {
			t.Fatal(err)
		}
		got, ok := r.URLAddr(parsed)
		if ok != (want != "") || (ok && got != want) {
			t.Errorf("%s: got %q %v, want %q", u, got, ok, want)
		}
		if ok {
			if p, err := r.Proxy(&http.Request{URL: parsed}); p != nil || err != nil {
				t.Errorf("%s: proxy %v %v", u, p, err)
			}
		}
	}
}

func TestResolverInvalid(t *testing.T) {
	for from, to := range map[string]string{
		"":                    "10.0.0.5",
		"a.test":              "",
		"https://a.test":      "10.0.0.5",
		"a.test/path":         "10.0.0.5",
		"a.test:https":        "10.0.0.5",
		"b.test":              "10.0.0.5:0",
		"c.test":              "10.0.0.5:99999",
		"a.test:443:10.0.0.5": "10.0.0.5",
	} {
		if _, err := request.ParseResolver(map[string]string{from: to}); err == nil {
			t.Errorf("%q = %q: expected an error", from, to)
		}
	}
	if _, err := request.ParseResolver(map[string]string{"a.test": "::1", "A.test": "::2"}); err == nil {
		t.Error("expected an error for the same host twice")
	}
}
