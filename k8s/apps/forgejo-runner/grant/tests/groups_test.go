// Runs the forge issuer's claim rules from talos/talconfig.yaml through the
// API server's own authentication CEL compiler.
// From this directory: go test -run TestGroups .
package main

import (
	"context"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/google/cel-go/common/types"
	authncel "k8s.io/apiserver/pkg/authentication/cel"
	"sigs.k8s.io/yaml"
)

type jwt struct {
	ClaimMappings struct {
		Groups struct{ Expression string }
	} `json:"claimMappings"`
}

func issuer(t *testing.T) jwt {
	raw, err := os.ReadFile("../../../../../talos/talconfig.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var tc struct{ ControlPlane struct{ Patches []string } }
	if err := yaml.Unmarshal(raw, &tc); err != nil {
		t.Fatal(err)
	}
	for _, p := range tc.ControlPlane.Patches {
		var m struct{ Machine struct{ Files []struct{ Path, Content string } } }
		if yaml.Unmarshal([]byte(p), &m) != nil {
			continue
		}
		for _, f := range m.Machine.Files {
			if strings.HasSuffix(f.Path, "authentication-config.yaml") {
				var ac struct{ JWT []jwt }
				if err := yaml.Unmarshal([]byte(f.Content), &ac); err != nil {
					t.Fatal(err)
				}
				return ac.JWT[0]
			}
		}
	}
	t.Fatal("no authentication config in talconfig")
	return jwt{}
}

func eval(t *testing.T, expr string, claims map[string]any) any {
	c := authncel.NewDefaultCompiler()
	res, err := c.CompileClaimsExpression(&authncel.ClaimMappingExpression{Expression: expr})
	if err != nil {
		t.Fatal(err)
	}
	v, _, err := res.Program.ContextEval(context.Background(), map[string]any{
		"claims": types.DefaultTypeAdapter.NativeToValue(claims)})
	if err != nil {
		t.Fatal(err)
	}
	return v.Value()
}

func TestGroups(t *testing.T) {
	j := issuer(t)
	for _, c := range []struct {
		name, ref, refType, event string
		want                      []string
	}{
		{"v tag is prod", "refs/tags/v1.2.0", "tag", "push",
			[]string{"forge:owner", "forge:owner:prod", "forge:repo:owner/site:prod"}},
		{"dev push is dev", "refs/heads/dev", "branch", "push",
			[]string{"forge:owner", "forge:owner:dev", "forge:repo:owner/site:dev"}},
		{"dev pull_request_target has no env", "refs/heads/dev", "branch", "pull_request_target",
			[]string{"forge:owner"}},
		{"main has no env", "refs/heads/main", "branch", "push", []string{"forge:owner"}},
		{"non-v tag has no env", "refs/tags/release-1", "tag", "push", []string{"forge:owner"}},
		{"branch named like a tag has no env", "refs/heads/refs/tags/v1", "branch", "push",
			[]string{"forge:owner"}},
	} {
		claims := map[string]any{
			"sub": "repo:owner/site:ref:" + c.ref, "repository_owner": "owner",
			"ref": c.ref, "ref_type": c.refType, "event_name": c.event,
			"ref_protected": false}
		// The API server drops empty groups from the result.
		var got []string
		for _, g := range eval(t, j.ClaimMappings.Groups.Expression, claims).([]any) {
			if g.(string) != "" {
				got = append(got, g.(string))
			}
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
