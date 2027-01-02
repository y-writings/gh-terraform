package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"strings"
)

type manifest struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Public bool   `json:"public"`
	Hook   struct {
		URL    string `json:"url"`
		Active bool   `json:"active"`
	} `json:"hook_attributes"`
	Permissions map[string]string `json:"default_permissions"`
	Events      []string          `json:"default_events"`
	Redirect    string            `json:"redirect_url"`
}

var filename = regexp.MustCompile("^[a-zA-Z0-9_-]+$")

func readJSON(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil || !json.Valid(data) {
		return errors.New("missing or invalid App JSON")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(dst) != nil {
		return errors.New("unexpected App JSON field or type")
	}
	return nil
}

func webURL(s string) bool {
	u, e := url.Parse(s)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && !strings.ContainsAny(s, "?#")
}

func loadProfile(root, name string) (profile, manifest, error) {
	var p profile
	var m manifest
	if !filename.MatchString(name) {
		return p, m, errors.New("set APP_PROFILE to a local profile name")
	}
	p, err := readLocal(root+"/../.mise/config.local.toml", name)
	if err != nil {
		return p, m, err
	}
	if !filename.MatchString(p.Manifest) || !filename.MatchString(p.Owner) || strings.TrimSpace(p.Name) == "" || p.Account == "" || p.Vault == "" || strings.Contains(p.Vault, "/") || !webURL(p.Homepage) || !webURL(p.Webhook) {
		return p, m, errors.New("check profile, vault and HTTPS URLs without parameters")
	}
	if p.RepositoryID <= 0 || p.Repository == "" || p.Environment == "" {
		return p, m, errors.New("set repository, numeric repository ID and environment")
	}
	if p.Registration != nil && (p.Registration.AppID <= 0 || p.Registration.Document == "" || !strings.HasPrefix(p.Registration.WebhookRef, "op://")) {
		return p, m, errors.New("incomplete App registration")
	}
	if p.Installation != nil && (p.Registration == nil || p.Installation.ID <= 0) {
		return p, m, errors.New("invalid installation or missing registration")
	}
	if err := readJSON(root+"/"+p.Manifest+".json", &m); err != nil {
		return p, m, err
	}
	if m.Public || m.Hook.Active || m.Name != "" || m.URL != "" || m.Hook.URL != "" || m.Redirect != "" || m.Permissions == nil || m.Events == nil {
		return p, m, errors.New("use private inactive policy with permissions and events, without connection values")
	}
	m.Name, m.URL, m.Hook.URL = p.Name, p.Homepage, p.Webhook
	return p, m, nil
}

func run(args []string) error {
	if len(args) != 1 {
		return errors.New("choose validate, create, refresh or check")
	}
	p, m, err := loadProfile("../github-apps", os.Getenv("APP_PROFILE"))
	if err != nil {
		return err
	}
	if args[0] == "validate" {
		fmt.Println("Profile syntax OK (offline)")
		return nil
	}
	if runtime.GOOS != "darwin" || os.Getenv("CI") != "" || os.Getenv("OP_SERVICE_ACCOUNT_TOKEN") != "" || os.Getenv("OP_CONNECT_HOST") != "" {
		return errors.New("use an interactive Mac outside CI")
	}
	switch args[0] {
	case "create":
		if p.Registration != nil || p.Installation != nil {
			return errors.New("create needs a new profile without an existing App or installation")
		}
		return create(p, m, command, github)
	case "refresh", "check":
		return check(p, m, command, github, args[0] == "refresh")
	}
	return errors.New("choose validate, create, refresh or check")
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
