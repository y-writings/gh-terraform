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

type profile struct {
	Manifest, Name, Owner, Homepage, Webhook, Account, Vault string
	Repository, Environment, Document                        string
	AppID                                                    int64 `json:"app_id"`
	InstallationID                                           int64 `json:"installation_id"`
	RepositoryID                                             int64 `json:"repository_id"`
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
	if err := readJSON(root+"/local/"+name+".json", &p); err != nil {
		return p, m, err
	}
	if !filename.MatchString(p.Manifest) || !filename.MatchString(p.Owner) || strings.TrimSpace(p.Name) == "" || p.Account == "" || p.Vault == "" || !webURL(p.Homepage) || !webURL(p.Webhook) {
		return p, m, errors.New("check profile, vault and HTTPS URLs without parameters")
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
		return errors.New("choose validate, create or check")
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
		if p.AppID != 0 || p.InstallationID != 0 || p.Document != "" {
			return errors.New("create needs a new profile without an existing App or installation")
		}
		return create(p, m, command, github)
	case "check":
		return check(p, m, command, github)
	}
	return errors.New("choose validate, create or check")
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
