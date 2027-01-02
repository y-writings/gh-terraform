package main

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func example(t *testing.T) (profile, manifest) {
	t.Helper()
	root := t.TempDir()
	for _, dir := range []string{"/.mise", "/github-apps"} {
		if err := os.Mkdir(root+dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for src, dst := range map[string]string{"/.mise/config.local.toml.example": "/.mise/config.local.toml", "/github-apps/deployment-gate.json": "/github-apps/deployment-gate.json"} {
		b, err := os.ReadFile("../.." + src)
		if err != nil {
			t.Fatal(err)
		}
		b = bytes.ReplaceAll(b, []byte("<owner>"), []byte("example-owner"))
		if err = os.WriteFile(root+dst, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	p, m, e := loadProfile(root+"/github-apps", "gate")
	if e != nil {
		t.Fatal(e)
	}
	if m.Public || m.Hook.Active || m.Permissions["deployments"] != "write" || len(m.Permissions) != 4 || !slices.Equal(m.Events, []string{"deployment_protection_rule"}) {
		t.Fatal("incorrect sample policy")
	}
	return p, m
}

func key(t *testing.T) []byte {
	t.Helper()
	k, e := rsa.GenerateKey(rand.Reader, 2048)
	if e != nil {
		t.Fatal(e)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)})
}

func TestCallback(t *testing.T) {
	_, m := example(t)
	codes := make(chan string, 2)
	host := "127.0.0.1:12345"
	h := registration(host, m, codes)
	get := func(host, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://"+host+path, nil))
		return w
	}
	if get("attacker.invalid", "/").Code != 403 {
		t.Fatal("foreign host")
	}
	page := html.UnescapeString(get(host, "/").Body.String())
	state := regexp.MustCompile(`state=([a-zA-Z0-9]+)`).FindStringSubmatch(page)
	if len(state) != 2 || !strings.Contains(page, `"active":false`) || !strings.Contains(page, "http://"+host+"/callback") {
		t.Fatal("form")
	}
	for _, q := range []string{"state=bad&code=test", "state=" + state[1] + "&code=test&code=other", "state=" + state[1] + "&code=../x"} {
		if get(host, "/callback?"+q).Code != 403 {
			t.Fatal("unsafe callback accepted")
		}
	}
	for range 2 {
		w := get(host, "/callback?state="+state[1]+"&code=single-use")
		if strings.Contains(w.Body.String(), "single-use") || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("callback leak")
		}
	}
	if len(codes) != 1 || <-codes != "single-use" {
		t.Fatal("callback replay")
	}
}

func TestConversion(t *testing.T) {
	private := key(t)
	for _, mode := range []string{"compatible", "replace", "missing", "lost-response", "read-retry", "op-failure", "patch-retry", "patch-failure", "conversion-failure", "conflict"} {
		t.Run(mode, func(t *testing.T) {
			p, _ := example(t)
			original := "synthetic-original"
			if mode == "compatible" {
				original = strings.Repeat("a", 64)
			}
			if mode == "missing" {
				original = ""
			}
			var writes, patches, retries, conversions, reads int
			var doc, note []byte
			var current string
			fail := errors.New("synthetic-confidential")
			run := func(b []byte, name string, a ...string) ([]byte, error) {
				args := strings.Join(a, " ")
				if name != "op" || !slices.Contains(a, "--cache=false") || strings.Contains(args, "synthetic") || strings.Contains(args, "PRIVATE KEY") {
					t.Fatal("unsafe arguments")
				}
				switch a[0] + " " + a[1] {
				case "item list":
					if mode == "conflict" || doc != nil {
						return []byte(`[{"id":"doc","title":"GitHub App example-gate-v2 PEM"}]`), nil
					}
					return []byte("[]"), nil
				case "document create":
					writes++
					doc = b
					if a[2] != "-" || !bytes.Equal(b, private) {
						t.Fatal("document input")
					}
					if mode == "lost-response" {
						return nil, fail
					}
					return []byte(`{"id":"doc"}`), nil
				case "document get":
					reads++
					if mode == "read-retry" && reads == 1 {
						return nil, fail
					}
					return doc, nil
				case "item create":
					writes++
					if mode == "op-failure" {
						return nil, fail
					}
					note = b
					var obj struct{ Fields []field }
					if a[2] != "-" || json.Unmarshal(note, &obj) != nil {
						t.Fatal("expected stdin JSON")
					}
					for _, f := range obj.Fields {
						if f.Label == "webhook_secret" && f.Type == "CONCEALED" {
							current = f.Value
						}
					}
					if !workerSecret.MatchString(current) || !bytes.Contains(note, []byte(original)) || bytes.Contains(note, []byte("app_id")) {
						t.Fatal("invalid note")
					}
					return []byte(`{"id":"note"}`), nil
				case "item get":
					return note, nil
				default:
					t.Fatal("unexpected CLI mutation")
					return nil, fail
				}
			}
			api := func(method, path, token string, body, v any) error {
				switch method {
				case "POST":
					conversions++
					if path != "/app-manifests/test/conversions" || token != "" {
						t.Fatal("conversion")
					}
					if mode == "conversion-failure" {
						return fail
					}
					c := v.(*conversion)
					c.Name = p.Name
					c.Owner.Login = p.Owner
					c.ID = 42
					c.PEM = string(private)
					c.Secret = original
				case "PATCH":
					patches++
					fields := body.(map[string]string)
					if path != "/app/hook/config" || len(fields) != 1 || current == "" || fields["secret"] != current || strings.Count(token, ".") != 2 || reads == 0 {
						t.Fatal("unsafe PATCH")
					}
					if mode == "patch-failure" || mode == "patch-retry" && patches == 1 {
						return fail
					}
				default:
					t.Fatal("unexpected request")
				}
				return nil
			}
			e := convert(p, "test", run, api, func(string) bool {
				retries++
				return retries == 1 && slices.Contains([]string{"lost-response", "read-retry", "patch-retry"}, mode)
			})
			wantErr := strings.HasSuffix(mode, "failure") || mode == "conflict"
			if (e != nil) != wantErr || e != nil && strings.Contains(e.Error(), "confidential") || conversions != 1 {
				t.Fatal("wrong result")
			}
			if !wantErr && writes != 2 || (mode == "conflict" || mode == "conversion-failure") && writes != 0 {
				t.Fatal("unexpected writes")
			}
			saved, err := readLocal(p.local.path, "gate")
			if err != nil || !bytes.HasPrefix(saved.local.source, p.local.source) || saved.Installation != nil || bytes.Contains(saved.local.source, private) || (current != "" && bytes.Contains(saved.local.source, []byte(current))) {
				t.Fatal("local configuration corrupted")
			}
			if wantErr && saved.Registration != nil || !wantErr && (saved.Registration == nil || *saved.Registration != (appRegistration{42, "doc", "op://Example/note/webhook_secret"})) {
				t.Fatal("unexpected registration")
			}
			want := 1
			if mode == "patch-retry" {
				want = 2
			}
			if mode == "compatible" || mode == "op-failure" || mode == "conversion-failure" || mode == "conflict" {
				want = 0
			}
			if patches != want {
				t.Fatal("wrong patch count")
			}
		})
	}
}

func TestCheck(t *testing.T) {
	p, m := example(t)
	p.Registration = &appRegistration{42, "document", "op://Example/note/webhook_secret"}
	p.Installation = &installation{52}
	private := key(t)
	for _, mode := range []string{"ok", "wrong-rule", "wrong-install", "extra-access", "suspended", "excess-permission", "wrong-hook", "wrong-target", "disabled", "second-rule"} {
		t.Run(mode, func(t *testing.T) {
			run := func(_ []byte, name string, a ...string) ([]byte, error) {
				if name == "op" && a[0] == "document" && a[1] == "get" {
					return private, nil
				}
				if name != "gh" || !slices.Contains(a, "GET") {
					t.Fatal("write in audit")
				}
				path := a[len(a)-1]
				if strings.HasSuffix(path, "/deployment_protection_rules") {
					id := 42
					if mode == "wrong-rule" {
						id = 52
					}
					count := 1
					if mode == "second-rule" {
						count = 2
					}
					return json.Marshal(map[string]any{"total_count": count, "custom_deployment_protection_rules": []any{map[string]any{"id": 72, "enabled": mode != "disabled", "app": map[string]int{"id": id}}}})
				}
				if path != "/repos/"+p.Owner+"/"+p.Repository {
					t.Fatal("unexpected operator GET")
				}
				id := 62
				if mode == "wrong-target" {
					id++
				}
				return json.Marshal(map[string]any{"id": id, "full_name": p.Owner + "/" + p.Repository})
			}
			api := func(method, path, token string, body, v any) error {
				switch path {
				case "/app/installations/52/access_tokens":
					if method != "POST" || strings.Count(token, ".") != 2 {
						t.Fatal("expected App JWT")
					}
					return json.Unmarshal([]byte(`{"token":"temporary"}`), v)
				case "/installation/repositories":
					if method != "GET" || token != "temporary" {
						t.Fatal("installation GET")
					}
					return json.Unmarshal([]byte(`{"total_count":1,"repositories":[{"id":62}]}`), v)
				case "/installation/token":
					if method != "DELETE" || token != "temporary" {
						t.Fatal("revoke")
					}
					return nil
				}
				if method != "GET" || body != nil || token == "" {
					t.Fatal("write in audit")
				}
				obj := map[string]any{"permissions": m.Permissions, "events": m.Events}
				switch path {
				case "/app":
					obj["name"] = p.Name
					obj["owner"] = map[string]string{"login": p.Owner}
					obj["id"] = 42
				case "/app/hook/config":
					obj["url"] = p.Webhook
					obj["content_type"] = "json"
					obj["insecure_ssl"] = "0"
					if mode == "wrong-hook" {
						obj["insecure_ssl"] = "1"
					}
				case "/repos/" + p.Owner + "/" + p.Repository + "/installation":
					obj["id"] = 52
					obj["app_id"] = 42
					obj["repository_selection"] = "selected"
					switch mode {
					case "wrong-install":
						obj["id"] = 55
					case "extra-access":
						obj["repository_selection"] = "all"
					case "suspended":
						obj["suspended_at"] = "today"
					case "excess-permission":
						obj["permissions"] = map[string]string{"administration": "write"}
					}
				default:
					t.Fatal("unexpected route")
				}
				data, _ := json.Marshal(obj)
				return json.Unmarshal(data, v)
			}
			if err := check(p, m, run, api, false); (err == nil) != (mode == "ok") {
				t.Fatal("unexpected audit result", err)
			}
			if mode == "ok" || mode == "extra-access" || mode == "wrong-install" {
				fresh := p
				if mode != "wrong-install" {
					fresh.Installation = nil
				}
				if err := check(fresh, m, run, api, true); (err == nil) != (mode == "ok") {
					t.Fatal("unexpected refresh result", err)
				}
				if mode == "ok" {
					saved, err := readLocal(p.local.path, "gate")
					if err != nil || saved.Installation == nil || saved.Installation.ID != 52 {
						t.Fatal("missing installation")
					}
					if err = check(p, m, run, api, true); err != nil {
						t.Fatal(err)
					}
				}
			}
		})
	}
}

func TestLoopback(t *testing.T) {
	_, m := example(t)
	client := &http.Client{Transport: &http.Transport{}}
	got, err := browser(m, func(_ []byte, name string, args ...string) ([]byte, error) {
		if name != "open" || !strings.HasPrefix(args[0], "http://127.0.0.1:") {
			t.Fatal("not loopback")
		}
		page, err := client.Get(args[0])
		if err != nil {
			return nil, err
		}
		defer page.Body.Close()
		b, _ := io.ReadAll(page.Body)
		s := regexp.MustCompile(`state=([a-zA-Z0-9]+)`).FindSubmatch(b)
		if len(s) != 2 {
			t.Fatal("missing state")
		}
		res, err := client.Get(args[0] + "callback?state=" + string(s[1]) + "&code=fake")
		if err != nil {
			return nil, err
		}
		res.Body.Close()
		return nil, nil
	})
	if err != nil || got != "fake" {
		t.Fatal("loopback failed", err)
	}
}

func TestInstallationScopeAndRevocation(t *testing.T) {
	for _, mode := range []string{"ok", "issue-failure", "missing-token", "excess-access", "list-failure", "extra-repo", "wrong-repo", "revoke-failure"} {
		t.Run(mode, func(t *testing.T) {
			var calls []string
			api := func(method, path, token string, body, v any) error {
				calls = append(calls, method+" "+path)
				switch path {
				case "/app/installations/52/access_tokens":
					b, _ := json.Marshal(body)
					if string(b) != `{"permissions":{"metadata":"read"}}` || token != "app" {
						t.Fatal("scope or JWT mismatch")
					}
					switch mode {
					case "issue-failure":
						return errors.New("unknown outcome")
					case "missing-token":
						return nil
					case "excess-access":
						return json.Unmarshal([]byte(`{"token":"temporary","permissions":{"contents":"write"}}`), v)
					}
					return json.Unmarshal([]byte(`{"token":"temporary","permissions":{"metadata":"read"}}`), v)
				case "/installation/repositories":
					if token != "temporary" {
						t.Fatal("wrong list token")
					}
					switch mode {
					case "list-failure":
						return errors.New("unavailable")
					case "extra-repo":
						return json.Unmarshal([]byte(`{"total_count":2,"repositories":[{"id":62}]}`), v)
					case "wrong-repo":
						return json.Unmarshal([]byte(`{"total_count":1,"repositories":[{"id":63}]}`), v)
					}
					return json.Unmarshal([]byte(`{"total_count":1,"repositories":[{"id":62}]}`), v)
				case "/installation/token":
					if token != "temporary" {
						t.Fatal("wrong revocation token")
					}
					if mode == "revoke-failure" {
						return errors.New("unavailable")
					}
					return nil
				}
				t.Fatal("unexpected endpoint")
				return nil
			}
			err := checkSelection(api, "app", 52, 62)
			if (err == nil) != (mode == "ok") {
				t.Fatal("unexpected selection result")
			}
			want := []string{"POST /app/installations/52/access_tokens"}
			if mode != "issue-failure" && mode != "missing-token" {
				if mode != "excess-access" {
					want = append(want, "GET /installation/repositories")
				}
				want = append(want, "DELETE /installation/token")
			}
			if !slices.Equal(want, calls) {
				t.Fatalf("requests: %v", calls)
			}
		})
	}
}

func TestLocalConflict(t *testing.T) {
	p, _ := example(t)
	if err := p.local.appendTable("registration", appRegistration{42, "doc", "op://Example/item/webhook_secret"}); err != nil {
		t.Fatal(err)
	}
	if err := p.local.appendTable("installation", installation{52}); err == nil {
		t.Fatal("overwrote concurrent edit")
	}
	saved, err := readLocal(p.local.path, "gate")
	if err != nil || saved.Registration == nil || saved.Installation != nil {
		t.Fatal("lost registration")
	}
	if err = saved.local.appendTable("registration", appRegistration{43, "other", "other"}); err == nil {
		t.Fatal("replaced existing registration")
	}
}
