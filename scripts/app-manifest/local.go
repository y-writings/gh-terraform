package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type appRegistration struct {
	AppID      int64  `toml:"app_id"`
	Document   string `toml:"document"`
	WebhookRef string `toml:"webhook_ref"`
}

type installation struct {
	ID int64 `toml:"id"`
}

type profile struct {
	Manifest, Name, Homepage, Webhook, Vault, Repository, Environment string
	RepositoryID                                                      int64            `toml:"repository_id"`
	Registration                                                      *appRegistration `toml:"registration"`
	Installation                                                      *installation    `toml:"installation"`
	Owner, Account                                                    string           `toml:"-"`
	local                                                             snapshot
}

type snapshot struct {
	path, name string
	source     []byte
}

func (s snapshot) decode() (profile, error) {
	var local struct {
		Env struct {
			Owner   string `toml:"GITHUB_OWNER"`
			Account string `toml:"TF_VAR_onepassword_account"`
		} `toml:"env"`
		Extra struct {
			Apps map[string]profile `toml:"github_apps"`
		} `toml:"_"`
	}
	if _, err := toml.Decode(string(s.source), &local); err != nil {
		return profile{}, errors.New("invalid local TOML or App settings")
	}
	p, ok := local.Extra.Apps[s.name]
	if !ok {
		return profile{}, errors.New("missing local App profile")
	}
	p.Owner, p.Account, p.local = local.Env.Owner, local.Env.Account, s
	return p, nil
}

func readLocal(path, name string) (profile, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return profile{}, errors.New("expected regular .mise/config.local.toml")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return profile{}, errors.New("cannot read local settings")
	}
	return (snapshot{path, name, b}).decode()
}

// Append only new tables. Re-encoding the whole file loses comments and
// settings outside this tool's ownership.
func (s snapshot) appendTable(table string, value any) error {
	failed := errors.New("cannot save connection; inspect local settings and recover manually")
	dir := filepath.Dir(s.path)
	lock := filepath.Join(dir, ".app-connection-lock")
	f, err := os.OpenFile(lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return errors.New("check local settings lock and write access")
	}
	defer os.Remove(lock)
	f.Close()
	var b bytes.Buffer
	b.Write(s.source)
	fmt.Fprintf(&b, "\n[_.github_apps.%s.%s]\n", s.name, table)
	if toml.NewEncoder(&b).Encode(value) != nil {
		return failed
	}
	next := snapshot{s.path, s.name, b.Bytes()}
	if _, err := next.decode(); err != nil {
		return failed
	}
	tmp, err := os.CreateTemp(dir, ".app-connection-*")
	if err != nil {
		return failed
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(b.Bytes())
	if err == nil {
		err = tmp.Sync()
	}
	if tmp.Close() != nil || err != nil {
		return failed
	}
	current, err := readLocal(s.path, s.name)
	if err != nil || !bytes.Equal(current.local.source, s.source) {
		return errors.New("local settings changed; reconcile manually before continuing")
	}
	if os.Rename(tmp.Name(), s.path) != nil {
		return failed
	}
	return nil
}
