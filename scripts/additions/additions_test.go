package main

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestNames(t *testing.T) {
	t.Chdir("../..")
	taken := inventory{key("collision"): true}
	for _, input := range []struct {
		src  string
		fork bool
	}{
		{`locals { repositories = {repo_abcd1234={name="Managed", unrelated=local.preset}} }`, false},
		{`locals { repositories = [{source_repo="project"}, {source_repo="another",fork_name="custom"}] }`, true},
	} {
		if err := inventoryFromHCL([]byte(input.src), input.fork, taken); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{
		`null`, `{}`, `[""]`, `[null]`, `[1]`, `[".github"]`, `["../x"]`, `["foo.git"]`, `["Foo","foo"]`, `["foo","foo"]`,
		`[{"name":"a","name":"b"}]`, `[{"visibility":"public"}]`, `{"visibility":"public"}`, `[{"owner":"someone"}]`,
		`["managed"]`, `["project-fork"]`, `["CUSTOM"]`, `["collision"]`, `["` + strings.Repeat("x", 101) + `"]`,
	} {
		if _, err := names([]byte(bad), maps.Clone(taken)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
	if _, err := names([]byte(`["My-app_1.0","Next"]`), taken); err != nil {
		t.Fatal(err)
	}
	if key("Test-project") != "repo_75c84d20" {
		t.Fatal("key changed")
	}
}

func TestAppend(t *testing.T) {
	base := []string{"one", "two"}
	for _, bad := range [][]string{nil, base, {"one"}, {"two", "one", "three"}, {"one", "Two", "three"}} {
		if appended(base, bad) == nil {
			t.Error("existing entry edited or no addition")
		}
	}
	if err := appended(base, []string{"one", "two", "three"}); err != nil {
		t.Fatal(err)
	}
}

func TestCommits(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, pair := range os.Environ() {
		k, _, _ := strings.Cut(pair, "=")
		if strings.HasPrefix(k, "GIT_") {
			t.Setenv(k, "")
			os.Unsetenv(k)
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	command := func(args ...string) string {
		b, err := exec.Command("git", args...).CombinedOutput()
		if err != nil {
			t.Fatal(string(b))
		}
		return strings.TrimSpace(string(b))
	}
	command("init", "-q", "--object-format=sha1")
	command("config", "user.name", "Test")
	command("config", "user.email", "test@example.com")
	write := func(path, data string) {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	commit := func() string {
		command("add", ".")
		command("commit", "-qm", "example")
		return command("rev-parse", "HEAD")
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	write(manifest, "[]")
	base := commit()
	write(manifest, `["added"]`)
	head := commit()
	command("update-index", "--chmod=+x", manifest)
	mode := command("commit-tree", command("write-tree"), "-p", head, "-m", "mode")
	if err := os.Remove(manifest); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("other", manifest); err != nil {
		t.Fatal(err)
	}
	link := commit()
	write("other", "unexpected")
	mixed := commit()
	command("checkout", "--detach", base)
	before, after, err := revisions(base, head)
	if err != nil || string(before) != "[]" || string(after) != `["added"]` {
		t.Fatal("wrong commit diff", err)
	}
	for _, bad := range []string{mode, link, mixed, base, "HEAD"} {
		if _, _, err := revisions(base, bad); err == nil {
			t.Error("accepted unsafe diff")
		}
	}
}

func samplePlan(t *testing.T, names []string) mockPlan {
	var policy map[string]rule
	if err := json.Unmarshal(policyJSON, &policy); err != nil {
		t.Fatal(err)
	}
	p := mockPlan{Format: "1.2"}
	for _, name := range names {
		for _, kind := range []string{"github_repository", "github_actions_repository_permissions", "github_workflow_repository_permissions", "github_repository_ruleset"} {
			r := policy[kind]
			c := resource{Address: address(kind, r, name), Type: kind, Mode: "managed", Provider: "registry.terraform.io/integrations/github"}
			c.Change.Actions = []string{"create"}
			c.Change.After = maps.Clone(r.After)
			field := "repository"
			if kind == "github_repository" {
				field = "name"
			}
			c.Change.After[field] = name
			c.Change.Unknown = map[string]any{"id": true}
			p.Changes = append(p.Changes, c)
		}
	}
	return p
}

func TestPlan(t *testing.T) {
	base, head := []string{"one"}, []string{"one", "two"}
	good := func() mockPlan { return incremental(samplePlan(t, base), samplePlan(t, head)) }
	if err := verify(good(), base, head); err != nil {
		t.Fatal(err)
	}
	reject := func(p mockPlan) {
		t.Helper()
		if verify(p, base, head) == nil {
			t.Fatal("accepted unsafe plan")
		}
	}
	reject(samplePlan(t, head))
	for _, actions := range [][]string{{"delete"}, {"update"}, {"read"}, {"delete", "create"}, {"create", "delete"}, {"forget"}, {"no-op"}, nil} {
		p := good()
		p.Changes[4].Change.Actions = actions
		reject(p)
	}
	for _, mutate := range []func(*mockPlan){
		func(p *mockPlan) { p.Changes = p.Changes[:7] },
		func(p *mockPlan) { p.Changes = append(p.Changes, p.Changes[0]) },
		func(p *mockPlan) { p.Changes[4].Type = "github_actions_secret" },
		func(p *mockPlan) { p.Changes[4].Mode = "data" },
		func(p *mockPlan) { p.Changes[4].Previous = "moved" },
		func(p *mockPlan) { p.Changes[4].Change.Importing = map[string]any{} },
		func(p *mockPlan) { p.Changes[4].Change.After["visibility"] = "private" },
		func(p *mockPlan) { p.Changes[4].Change.Unknown["visibility"] = true },
		func(p *mockPlan) { p.Changes[5].Change.After["sha_pinning_required"] = false },
		func(p *mockPlan) { p.Changes[6].Change.After["repository"] = "one" },
		func(p *mockPlan) { p.Changes[7].Change.After["enforcement"] = "disabled" },
		func(p *mockPlan) { p.Deferred = []any{1} },
		func(p *mockPlan) { p.Drift = []any{1} },
	} {
		p := good()
		mutate(&p)
		reject(p)
	}
}
