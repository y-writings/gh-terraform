package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
)

type policy struct {
	Permissions map[string]string
	Events      []string
}

func (s policy) matches(m manifest) bool {
	events := slices.Clone(s.Events)
	want := slices.Clone(m.Events)
	slices.Sort(events)
	slices.Sort(want)
	return maps.Equal(s.Permissions, m.Permissions) && slices.Equal(events, want)
}

// The App needs no administration permission. Environment reads use the
// operator's existing GitHub CLI session, separately from App JWT requests.
func adminGet(run runner, path string, v any) error {
	b, err := run(nil, "gh", "api", "--hostname", "github.com", "--method", "GET", path)
	if err != nil || json.Unmarshal(b, v) != nil {
		return errors.New("administrator GET failed; check CLI access")
	}
	return nil
}

func check(p profile, m manifest, run runner, api apiCall, refresh bool) error {
	if p.Registration == nil || (!refresh && p.Installation == nil) {
		return errors.New("set numeric connection IDs, PEM Document, repository and environment")
	}
	pem, err := p.op(run, nil, "document", "get", p.Registration.Document)
	if err != nil {
		return errors.New("cannot read PEM Document")
	}
	token, err := jwt(p.Registration.AppID, pem)
	if err != nil {
		return err
	}
	var app struct {
		policy
		ID    int64
		Name  string
		Owner struct{ Login string }
	}
	if err = api("GET", "/app", token, nil, &app); err != nil {
		return err
	}
	if app.ID != p.Registration.AppID || app.Name != p.Name || !strings.EqualFold(app.Owner.Login, p.Owner) || !app.matches(m) {
		return errors.New("App identity, permissions or subscription mismatch")
	}
	var hook struct {
		URL     string
		SSL     string `json:"insecure_ssl"`
		Content string `json:"content_type"`
	}
	if err = api("GET", "/app/hook/config", token, nil, &hook); err != nil {
		return err
	}
	if hook.URL != p.Webhook || hook.SSL != "0" || hook.Content != "json" {
		return errors.New("check webhook URL, JSON and SSL verification")
	}
	path := "/repos/" + url.PathEscape(p.Owner) + "/" + url.PathEscape(p.Repository)
	var repo struct {
		ID       int64
		FullName string `json:"full_name"`
	}
	if err = adminGet(run, path, &repo); err != nil {
		return err
	}
	if repo.ID != p.RepositoryID || !strings.EqualFold(repo.FullName, p.Owner+"/"+p.Repository) {
		return errors.New("repository identity mismatch")
	}
	var inst struct {
		policy
		ID        int64
		AppID     int64   `json:"app_id"`
		Selection string  `json:"repository_selection"`
		Suspended *string `json:"suspended_at"`
	}
	if err = api("GET", path+"/installation", token, nil, &inst); err != nil {
		return err
	}
	if inst.ID <= 0 || (p.Installation != nil && inst.ID != p.Installation.ID) || inst.AppID != p.Registration.AppID || inst.Selection != "selected" || inst.Suspended != nil || !inst.matches(m) {
		return errors.New("installation, selection, permissions or subscriptions differ")
	}
	if err = checkSelection(api, token, inst.ID, repo.ID); err != nil {
		return err
	}
	if refresh {
		if p.Installation == nil {
			return p.local.appendTable("installation", installation{inst.ID})
		}
		return nil
	}
	var rules struct {
		Total int `json:"total_count"`
		Rules []struct {
			ID      int64
			Enabled bool
			App     struct{ ID int64 }
		} `json:"custom_deployment_protection_rules"`
	}
	if err = adminGet(run, path+"/environments/"+url.PathEscape(p.Environment)+"/deployment_protection_rules", &rules); err != nil {
		return err
	}
	if rules.Total != 1 || len(rules.Rules) != 1 || !rules.Rules[0].Enabled || rules.Rules[0].App.ID != p.Registration.AppID || rules.Rules[0].ID <= 0 {
		return errors.New("expected exactly one enabled custom rule for this App; inspect existing rule IDs before cutover")
	}
	fmt.Println("Target installation and custom rule match. Verify visibility, Active, reviewers and branch policy separately.")
	return nil
}

// A user-scoped list can hide other selected repositories. Request metadata
// only, without a repository filter, and revoke this token before returning.
func checkSelection(api apiCall, jwt string, installationID, repositoryID int64) (err error) {
	var access struct {
		Token       string
		Permissions map[string]string
	}
	scope := map[string]string{"metadata": "read"}
	path := fmt.Sprintf("/app/installations/%d/access_tokens", installationID)
	err = api("POST", path, jwt, map[string]any{"permissions": scope}, &access)
	if access.Token == "" {
		return errors.New("installation token unavailable; any unconfirmed issuance expires within one hour")
	}
	defer func() {
		if api("DELETE", "/installation/token", access.Token, nil, nil) != nil {
			err = errors.Join(err, errors.New("token revocation unconfirmed; allow one hour for expiry"))
		}
	}()
	if err != nil {
		return err
	}
	if access.Permissions != nil && !maps.Equal(access.Permissions, scope) {
		return errors.New("unexpected token permissions")
	}
	var selection struct {
		Total        int `json:"total_count"`
		Repositories []struct{ ID int64 }
	}
	if err = api("GET", "/installation/repositories", access.Token, nil, &selection); err != nil {
		return err
	}
	if selection.Total != 1 || len(selection.Repositories) != 1 || selection.Repositories[0].ID != repositoryID {
		return errors.New("expected a single selected repository matching the target")
	}
	return nil
}
