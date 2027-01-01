package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"regexp"
	"sync"
	"time"
)

var form = template.Must(template.New("registration").Parse(`<!doctype html>
<meta charset="utf-8"><title>GitHub App</title>
<form method="post" action="https://github.com/settings/apps/new?state={{.State}}">
<input type="hidden" name="manifest" value="{{.Manifest}}">
<button>Continue to GitHub</button></form>
<script nonce="{{.Nonce}}">document.forms[0].submit()</script>`))

var validCode = regexp.MustCompile("^[A-Za-z0-9_-]{1,256}$")

func registration(host string, m manifest, codes chan<- string) http.Handler {
	state, nonce := rand.Text(), rand.Text()
	m.Redirect = "http://" + host + "/callback"
	data, _ := json.Marshal(m)
	var start, finish sync.Once
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; form-action https://github.com; script-src 'nonce-"+nonce+"'")
		if r.Host != host || r.Method != "GET" {
			w.WriteHeader(403)
			return
		}
		switch r.URL.Path {
		case "/":
			start.Do(func() {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_ = form.Execute(w, struct{ State, Nonce, Manifest string }{state, nonce, string(data)})
			})
		case "/callback":
			q := r.URL.Query()
			if len(q["state"]) != 1 || len(q["code"]) != 1 || subtle.ConstantTimeCompare([]byte(state), []byte(q.Get("state"))) != 1 || !validCode.MatchString(q.Get("code")) {
				w.WriteHeader(403)
				return
			}
			// Replace the temporary callback URL before conversion. No credentials in the response.
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, `<!doctype html><script nonce="`+nonce+`">history.replaceState(null,"","/done")</script>Return to the terminal. Close this window.`)
			finish.Do(func() { codes <- q.Get("code") })
		case "/done":
			io.WriteString(w, "Return to the terminal to check registration. Close this private window.")
		default:
			w.WriteHeader(404)
		}
	})
}

func browser(m manifest, exec runner) (string, error) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", errors.New("cannot start local callback")
	}
	codes := make(chan string, 1)
	host := l.Addr().String()
	server := http.Server{Handler: registration(host, m, codes), ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, ErrorLog: log.New(io.Discard, "", 0)}
	defer server.Close()
	stopped := make(chan struct{})
	go func() { _ = server.Serve(l); close(stopped) }()
	if _, err := exec(nil, "open", "http://"+host+"/"); err != nil {
		return "", errors.New("browser launch failed")
	}
	select {
	case code := <-codes:
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
		return code, nil
	case <-stopped:
		return "", errors.New("callback server stopped")
	case <-time.After(15 * time.Minute):
		return "", errors.New("callback timed out; check GitHub before creating again")
	}
}
