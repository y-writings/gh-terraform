package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

const root = "terraform/work-repository-additions"
const manifest = root + "/repositories.json"

func key(name string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(name)))
	return fmt.Sprintf("repo_%x", sum[:4])
}

type inventory map[string]bool

// Only evaluate the identity fields. Other work settings refer to presets.
func inventoryFromHCL(src []byte, fork bool, taken inventory) error {
	file, diags := hclsyntax.ParseConfig(src, "locals.tf", hcl.InitialPos)
	invalid := errors.New("cannot determine existing repository identities")
	if diags.HasErrors() {
		return invalid
	}
	for _, block := range file.Body.(*hclsyntax.Body).Blocks {
		attr := block.Body.Attributes["repositories"]
		if block.Type != "locals" || attr == nil {
			continue
		}
		if fork {
			list, ok := attr.Expr.(*hclsyntax.TupleConsExpr)
			if !ok {
				return invalid
			}
			for _, expr := range list.Exprs {
				v, d := expr.Value(nil)
				if d.HasErrors() || !v.Type().IsObjectType() {
					return invalid
				}
				fields := v.AsValueMap()
				name := fields["fork_name"]
				if name == cty.NilVal || name.IsNull() || name.RawEquals(cty.StringVal("")) {
					source := fields["source_repo"]
					if source.Type() != cty.String || source.IsNull() {
						return invalid
					}
					name = cty.StringVal(source.AsString() + "-fork")
				}
				if name.Type() != cty.String {
					return invalid
				}
				taken[strings.ToLower(name.AsString())] = true
			}
		} else {
			obj, ok := attr.Expr.(*hclsyntax.ObjectConsExpr)
			if !ok {
				return invalid
			}
			for _, item := range obj.Items {
				k, d := item.KeyExpr.Value(nil)
				if d.HasErrors() || k.Type() != cty.String || k.IsNull() {
					return invalid
				}
				taken[k.AsString()] = true
				fields, d := hcl.ExprMap(item.ValueExpr)
				if d.HasErrors() {
					return invalid
				}
				found := false
				for _, field := range fields {
					fieldName, d := field.Key.Value(nil)
					if d.HasErrors() {
						return invalid
					}
					if !fieldName.RawEquals(cty.StringVal("name")) {
						continue
					}
					name, d := field.Value.Value(nil)
					if d.HasErrors() || name.Type() != cty.String || name.IsNull() {
						return invalid
					}
					taken[strings.ToLower(name.AsString())] = true
					found = true
				}
				if !found {
					return invalid
				}
			}
		}
		return nil
	}
	return invalid
}

func existing() (inventory, error) {
	taken := inventory{}
	for dir, fork := range map[string]bool{"work": false, "fork": true} {
		src, err := os.ReadFile("terraform/" + dir + "-repositories/locals.tf")
		if err != nil {
			return nil, err
		}
		if err = inventoryFromHCL(src, fork, taken); err != nil {
			return nil, err
		}
	}
	return taken, nil
}

func names(data []byte, taken inventory) ([]string, error) {
	// A string array has no object keys to repeat or optional fields to smuggle in.
	var schema struct {
		Items struct {
			Pattern string
			Not     struct{ Pattern string }
		}
	}
	raw, err := os.ReadFile(root + "/repositories.schema.json")
	if err != nil || json.Unmarshal(raw, &schema) != nil {
		return nil, errors.New("invalid name schema")
	}
	allowed := regexp.MustCompile(schema.Items.Pattern)
	excluded := regexp.MustCompile(schema.Items.Not.Pattern)
	var list []string
	if json.Unmarshal(data, &list) != nil || list == nil {
		return nil, errors.New("expected an array of names")
	}
	for _, name := range list {
		lower := strings.ToLower(name)
		if !allowed.MatchString(name) || excluded.MatchString(name) || taken[lower] || taken[key(name)] {
			return nil, errors.New("invalid or conflicting repository name or key")
		}
		taken[lower], taken[key(name)] = true, true
	}
	return list, nil
}

func appended(base, head []string) error {
	if len(head) <= len(base) || !slices.Equal(base, head[:len(base)]) {
		return errors.New("expected only new names appended to the list")
	}
	return nil
}
