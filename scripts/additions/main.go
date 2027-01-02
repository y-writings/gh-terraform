// Command additions checks trusted local code against names only. No live plan input.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	if err := os.Chdir(".."); err != nil {
		os.Exit(1)
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Offline repository checks passed (mock provider only)")
}

func git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Env = append(os.Environ(), "GIT_NO_REPLACE_OBJECTS=1", "GIT_NO_LAZY_FETCH=1")
	return cmd.Output()
}

func revisions(base, head string) ([]byte, []byte, error) {
	sha := regexp.MustCompile("^[a-f0-9]{40}$")
	invalid := errors.New("use full local commit IDs with the trusted base checked out")
	if !sha.MatchString(base) || !sha.MatchString(head) {
		return nil, nil, invalid
	}
	current, err := git("rev-parse", "HEAD")
	if err != nil || strings.TrimSpace(string(current)) != base {
		return nil, nil, invalid
	}
	if _, err = git("diff-index", "--quiet", "--ignore-submodules=none", base, "--"); err != nil {
		return nil, nil, errors.New("use a clean trusted checkout")
	}
	if _, err = git("merge-base", "--is-ancestor", base, head); err != nil {
		return nil, nil, invalid
	}
	raw, err := git("diff-tree", "-r", "--no-renames", "--ignore-submodules=none", "--no-abbrev", "--raw", "-z", base, head)
	fields := bytes.Split(raw, []byte{0})
	if err != nil || len(fields) != 3 || string(fields[1]) != manifest || !bytes.HasPrefix(fields[0], []byte(":100644 100644 ")) || !bytes.HasSuffix(fields[0], []byte(" M")) {
		return nil, nil, errors.New("only the existing regular manifest may change")
	}
	before, err := git("cat-file", "blob", base+":"+manifest)
	if err != nil {
		return nil, nil, invalid
	}
	after, err := git("cat-file", "blob", head+":"+manifest)
	return before, after, err
}

func run(args []string) error {
	taken, err := existing()
	if err != nil {
		return err
	}
	var before, after []byte
	switch len(args) {
	case 0:
		before, err = os.ReadFile(manifest)
	case 2:
		before, after, err = revisions(args[0], args[1])
	default:
		return errors.New("provide either no arguments or BASE_SHA HEAD_SHA")
	}
	if err != nil {
		return err
	}
	base, err := names(before, maps.Clone(taken))
	if err != nil {
		return err
	}
	if len(args) == 0 {
		if len(base) > 0 {
			after, before, base = before, []byte("[]"), nil
		} else {
			after = []byte(`["offline-sample-project"]`)
		}
	}
	head, err := names(after, taken)
	if err != nil {
		return err
	}
	if err = appended(base, head); err != nil {
		return err
	}
	return checkPlans(before, after, base, head)
}

// Use a fresh directory and only the reviewed modules. Do not copy local
// tfvars, backend metadata, additional test files or provider credentials.
func checkPlans(before, after []byte, base, head []string) error {
	mirror, err := filepath.Abs(os.Getenv("ADDITIONS_MIRROR"))
	if err != nil || os.Getenv("ADDITIONS_MIRROR") == "" {
		return errors.New("set ADDITIONS_MIRROR to an offline Terraform filesystem mirror")
	}
	tmp, err := os.MkdirTemp("", "repository-check-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for _, dir := range []string{root, "terraform/modules/repository", "terraform/modules/governance"} {
		if err = os.MkdirAll(filepath.Join(tmp, dir), 0700); err != nil {
			return err
		}
		tracked, err := git("ls-files", "-z", "--", ":(glob)"+dir+"/*.tf")
		if err != nil {
			return err
		}
		files := strings.Split(strings.TrimSuffix(string(tracked), "\x00"), "\x00")
		if dir == root {
			files = append(files, root+"/offline.tftest.hcl", root+"/.terraform.lock.hcl")
		}
		for _, file := range files {
			data, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			if err = os.WriteFile(filepath.Join(tmp, file), data, 0600); err != nil {
				return err
			}
		}
	}
	config := filepath.Join(tmp, "terraform.rc")
	if err = os.WriteFile(config, []byte(fmt.Sprintf("provider_installation {\n filesystem_mirror {\n path = %q\n }\n}\n", mirror)), 0600); err != nil {
		return err
	}
	tf := func(args ...string) ([]byte, error) {
		cmd := exec.Command("terraform", args...)
		cmd.Dir = filepath.Join(tmp, root)
		cmd.Env = []string{"HOME=" + tmp, "PATH=" + os.Getenv("PATH"), "CHECKPOINT_DISABLE=1", "TF_CLI_CONFIG_FILE=" + config}
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("offline terraform %s failed", args[0])
		}
		return out, nil
	}
	if err = os.WriteFile(filepath.Join(tmp, manifest), before, 0600); err != nil {
		return err
	}
	for _, args := range [][]string{{"fmt", "-check", "-recursive", ".."}, {"init", "-backend=false", "-input=false", "-lockfile=readonly"}, {"validate"}} {
		if _, err = tf(args...); err != nil {
			return err
		}
	}
	plans := []mockPlan{}
	for _, candidate := range []struct {
		data  []byte
		names []string
	}{{before, base}, {after, head}} {
		if err = os.WriteFile(filepath.Join(tmp, manifest), candidate.data, 0600); err != nil {
			return err
		}
		output, err := tf("test", "-json", "-verbose")
		if err != nil {
			return err
		}
		plan, err := decodePlan(output)
		if err != nil {
			return err
		}
		if err = verify(plan, nil, candidate.names); err != nil {
			return err
		}
		plans = append(plans, plan)
	}
	return verify(incremental(plans[0], plans[1]), base, head)
}

func decodePlan(output []byte) (mockPlan, error) {
	dec := json.NewDecoder(bytes.NewReader(output))
	var plan *mockPlan
	for {
		var event struct {
			Plan *mockPlan `json:"test_plan"`
		}
		err := dec.Decode(&event)
		if err == io.EOF {
			break
		}
		if err != nil {
			return mockPlan{}, errors.New("invalid Terraform test stream")
		}
		if event.Plan != nil {
			if plan != nil {
				return mockPlan{}, errors.New("multiple mock plans")
			}
			plan = event.Plan
		}
	}
	if plan == nil {
		return mockPlan{}, errors.New("missing mock plan")
	}
	return *plan, nil
}
