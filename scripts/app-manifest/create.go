package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

type runner func([]byte, string, ...string) ([]byte, error)

func command(input []byte, name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = bytes.NewReader(input)
	var out bytes.Buffer
	cmd.Stdout = &out
	// Discard stderr, including any CLI diagnostics that quote input.
	if cmd.Run() != nil {
		return nil, errors.New("local command failed")
	}
	return out.Bytes(), nil
}

func (p profile) op(run runner, input []byte, args ...string) ([]byte, error) {
	return run(input, "op", append(args, "--cache=false", "--account="+p.Account, "--vault="+p.Vault)...)
}

type item struct{ ID, Title string }

func (p profile) items(run runner) ([]item, error) {
	b, e := p.op(run, nil, "item", "list", "--format=json")
	var items []item
	if e != nil || json.Unmarshal(b, &items) != nil || items == nil {
		return nil, errors.New("cannot list destination vault")
	}
	return items, nil
}

type conversion struct {
	ID           int64
	Name, PEM    string
	Owner        struct{ Login string }
	Secret       string `json:"webhook_secret"`
	ClientSecret string `json:"client_secret"`
}

type field struct {
	Label string `json:"label"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

var workerSecret = regexp.MustCompile("^[a-zA-Z0-9]{64}$")

func hookSecret(original string) string {
	if workerSecret.MatchString(original) {
		return original
	}
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 64)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			panic("secure random source unavailable")
		}
		b[i] = alphabet[n.Int64()]
	}
	return string(b)
}

func create(p profile, m manifest, run runner, api apiCall) error {
	items, err := p.items(run)
	if err != nil {
		return err
	}
	for _, v := range items {
		if v.Title == "GitHub App "+p.Name || v.Title == "GitHub App "+p.Name+" PEM" {
			return errors.New("choose a fresh App name; destination already exists")
		}
	}
	code, err := browser(m, run)
	if err != nil {
		return err
	}
	scanner := bufio.NewScanner(os.Stdin)
	return convert(p, code, run, api, func(stage string) bool {
		fmt.Fprintf(os.Stderr, "%s incomplete. Keep this process open. Check the destination, then type retry to repeat this step: ", stage)
		return scanner.Scan() && scanner.Text() == "retry"
	})
}

type retryPrompt func(string) bool

func convert(p profile, code string, run runner, api apiCall, retry retryPrompt) error {
	var app conversion
	if api("POST", "/app-manifests/"+code+"/conversions", "", nil, &app) != nil || app.ID <= 0 || app.PEM == "" {
		return errors.New("conversion incomplete; inspect GitHub before any new registration")
	}
	if !strings.EqualFold(app.Owner.Login, p.Owner) || app.Name != p.Name {
		return errors.New("unexpected owner or App name; inspect registration and recover credentials manually")
	}
	prefix := "GitHub App " + p.Name
	secret := hookSecret(app.Secret)
	fields := []field{{"webhook_secret", "CONCEALED", secret}}
	if app.Secret != "" && secret != app.Secret {
		fields = append(fields, field{"initial_secret", "CONCEALED", app.Secret})
	}
	if app.ClientSecret != "" {
		fields = append(fields, field{"client_secret", "CONCEALED", app.ClientSecret})
	}
	note, _ := json.Marshal(map[string]any{"category": "SECURE_NOTE", "title": prefix, "fields": fields})
	doc, err := p.save(run, retry, prefix+" PEM", []byte(app.PEM), true)
	if err != nil {
		return err
	}
	itemID, err := p.save(run, retry, prefix, note, false)
	if err != nil {
		return err
	}
	if secret != app.Secret {
		// Only this fresh conversion can authorize a write. Every retry uses the saved value.
		for {
			token, err := jwt(app.ID, []byte(app.PEM))
			if err != nil {
				return err
			}
			if api("PATCH", "/app/hook/config", token, map[string]string{"secret": secret}, nil) == nil {
				break
			}
			if !retry("Webhook configuration") {
				return errors.New("hook unconfirmed; keep inactive and reconcile with saved webhook_secret")
			}
		}
	}
	reg := appRegistration{app.ID, doc, "op://" + p.Vault + "/" + itemID + "/webhook_secret"}
	if err := p.local.appendTable("registration", reg); err != nil {
		return err
	}
	fmt.Println("Saved. Keep the webhook inactive until deployment and verification.")
	return nil
}

// An ambiguous create may have succeeded. Match the stored contents before
// advancing, never edit an existing item or blindly repeat a write.
func (p profile) save(run runner, retry retryPrompt, title string, data []byte, document bool) (string, error) {
	attempted := false
	var knownID string
	for {
		if knownID != "" {
			if p.matches(run, knownID, data, document) {
				return knownID, nil
			}
			if !retry("item read-back") {
				return "", errors.New("cannot verify saved item; keep App inactive")
			}
			continue
		}
		list, err := p.items(run)
		if err == nil {
			var matches []item
			for _, v := range list {
				if v.Title == title {
					matches = append(matches, v)
				}
			}
			if len(matches) > 0 {
				if attempted && len(matches) == 1 && p.matches(run, matches[0].ID, data, document) {
					return matches[0].ID, nil
				}
				return "", errors.New("item conflict; stop and inspect the vault")
			}
			attempted = true
			var out []byte
			if document {
				out, err = p.op(run, data, "document", "create", "-", "--title="+title, "--file-name=app.pem", "--format=json")
			} else {
				out, err = p.op(run, data, "item", "create", "-", "--format=json")
			}
			var created item
			if err == nil && json.Unmarshal(out, &created) == nil && created.ID != "" {
				knownID = created.ID
				continue
			}
		}
		if !retry("storage") {
			return "", errors.New("incomplete storage; leave the new App inactive and recover before use")
		}
	}
}

func (p profile) matches(run runner, id string, data []byte, document bool) bool {
	if id == "" {
		return false
	}
	if document {
		b, e := p.op(run, nil, "document", "get", id)
		return e == nil && bytes.Equal(b, data)
	}
	b, e := p.op(run, nil, "item", "get", id, "--format=json", "--reveal")
	var got, want struct{ Fields []field }
	if e != nil || json.Unmarshal(b, &got) != nil || json.Unmarshal(data, &want) != nil {
		return false
	}
	for _, f := range want.Fields {
		found := false
		for _, v := range got.Fields {
			if v == f {
				found = true
			}
		}
		if !found {
			return false
		}
	}
	return true
}
