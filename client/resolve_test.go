package client

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/taybart/rest/request"
)

// httptest's cert is for example.com, so verifying it needs the name in the
// url and not the address it's resolved to
func TestResolve(t *testing.T) {
	var host, sni string
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host = r.Host
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, "https://example.com/", http.StatusFound)
			return
		}
		w.Write([]byte("resolved " + r.Proto))
	}))
	srv.TLS = &tls.Config{GetConfigForClient: func(h *tls.ClientHelloInfo) (*tls.Config, error) {
		sni = h.ServerName
		return nil, nil
	}}
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()

	cfg := request.DefaultConfig()
	cfg.Resolve = map[string]string{"example.com:443": srv.Listener.Addr().String()}
	pool := x509.NewCertPool()
	pool.AddCert(srv.Certificate())

	for _, insecure := range []bool{false, true} {
		cfg.InsecureNoVerifyTLS = insecure
		c, err := New(cfg)
		if err != nil {
			t.Fatal(err)
		}
		if !insecure {
			tr := c.client.Transport.(*http.Transport)
			if tr.TLSClientConfig == nil {
				tr.TLSClientConfig = &tls.Config{}
			}
			tr.TLSClientConfig.RootCAs = pool
		}
		for _, path := range []string{"/", "/redirect"} {
			host, sni = "", ""
			res, err := c.Run(request.Request{Method: "GET", URL: "https://example.com" + path})
			if err != nil {
				t.Fatalf("insecure %v %s: %v", insecure, path, err)
			}
			if string(res.Body) != "resolved HTTP/2.0" || host != "example.com" {
				t.Errorf("insecure %v %s: body %q host %q", insecure, path, res.Body, host)
			}
			if path == "/" && sni != "example.com" {
				t.Errorf("insecure %v: sni %q", insecure, sni)
			}
		}
		c.client.CloseIdleConnections()
	}
}

func TestResolveSocket(t *testing.T) {
	var host string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host = r.Host
		up := websocket.Upgrader{}
		if conn, err := up.Upgrade(w, r, nil); err == nil {
			conn.Close()
		}
	}))
	defer srv.Close()
	cfg := request.DefaultConfig()
	cfg.Resolve = map[string]string{"socket.test": strings.TrimPrefix(srv.URL, "http://")}
	c, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	conn, _, err := c.dialSocket(request.Socket{URL: "ws://socket.test/ws"}, "listen")
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if host != "socket.test" {
		t.Errorf("host %q", host)
	}
}
