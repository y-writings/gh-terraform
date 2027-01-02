package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
)

// Independent review boundary for the pinned provider's mock creation defaults.
//
//go:embed policy.json
var policyJSON []byte

type rule struct {
	Module, Resource string
	Unknown          []string
	After            map[string]any
}
type resource struct {
	Address, Mode, Type string
	Provider            string `json:"provider_name"`
	Previous            string `json:"previous_address"`
	Deposed             string
	Change              struct {
		Actions   []string
		Before    any
		After     map[string]any
		Unknown   map[string]any `json:"after_unknown"`
		Importing any
	}
}
type mockPlan struct {
	Format   string     `json:"plan_format_version"`
	Changes  []resource `json:"resource_changes"`
	Drift    []any      `json:"resource_drift"`
	Deferred []any      `json:"deferred_changes"`
}

// Terraform includes null optional arguments and empty block lists.
func populated(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, x := range v {
			if y := populated(x); y != nil {
				out[k] = y
			}
		}
		return out
	case []any:
		if len(v) == 0 {
			return nil
		}
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = populated(x)
		}
		return out
	}
	return value
}

func hasUnknown(x any) bool {
	switch v := x.(type) {
	case map[string]any:
		for _, child := range v {
			if hasUnknown(child) {
				return true
			}
		}
	case []any:
		for _, child := range v {
			if hasUnknown(child) {
				return true
			}
		}
	default:
		return v != false
	}
	return false
}

func address(kind string, r rule, name string) string {
	return fmt.Sprintf("module.%s[%q].%s.%s", r.Module, key(name), kind, r.Resource)
}

func verify(plan mockPlan, base, head []string) error {
	var policy map[string]rule
	rejected := errors.New("unexpected mock plan or repository configuration")
	if json.Unmarshal(policyJSON, &policy) != nil || plan.Format != "1.2" || len(plan.Drift)+len(plan.Deferred) != 0 || len(base) > len(head) {
		return rejected
	}
	expected := map[string]string{}
	for _, name := range head {
		for kind, r := range policy {
			addr := address(kind, r, name)
			expected[addr] = name
		}
	}
	if len(expected) != len(head)*len(policy) {
		return rejected
	}
	for _, c := range plan.Changes {
		name, ok := expected[c.Address]
		r, known := policy[c.Type]
		change := c.Change
		if !ok || !known || c.Address != address(c.Type, r, name) {
			return rejected
		}
		if c.Mode != "managed" || c.Provider != "registry.terraform.io/integrations/github" {
			return rejected
		}
		if c.Previous != "" || c.Deposed != "" || change.Importing != nil || len(change.Actions) != 1 {
			return rejected
		}
		delete(expected, c.Address)
		target := "repository"
		if c.Type == "github_repository" {
			target = "name"
		}
		after := maps.Clone(r.After)
		after[target] = name
		if !reflect.DeepEqual(populated(change.After), after) {
			return rejected
		}
		if slices.Contains(base, name) {
			if change.Actions[0] != "no-op" || !reflect.DeepEqual(change.Before, change.After) || hasUnknown(change.Unknown) {
				return rejected
			}
			continue
		}
		if change.Actions[0] != "create" || change.Before != nil {
			return rejected
		}
		for k, v := range change.Unknown {
			if hasUnknown(v) && (!slices.Contains(r.Unknown, k) || v != true) {
				return rejected
			}
		}
	}
	if len(expected) != 0 {
		return rejected
	}
	return nil
}

// Both Terraform test plans start empty. Model the verified base as present
// for the synthetic delta. This cannot detect real drift or a lost state.
func incremental(before, after mockPlan) mockPlan {
	existing := map[string]resource{}
	for _, c := range before.Changes {
		existing[c.Address] = c
	}
	for i, c := range after.Changes {
		if old, ok := existing[c.Address]; ok && reflect.DeepEqual(old, c) {
			delta := &after.Changes[i].Change
			delta.Actions = []string{"no-op"}
			delta.Before = c.Change.After
			delta.Unknown = nil
		}
	}
	return after
}
