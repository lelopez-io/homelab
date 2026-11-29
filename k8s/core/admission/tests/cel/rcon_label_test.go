// Runs rcon-label.yaml through the API server's CEL environment.
package celtest

import (
	"os"
	"testing"

	"github.com/google/cel-go/cel"
	"k8s.io/apimachinery/pkg/util/version"
	"k8s.io/apiserver/pkg/cel/environment"
	"sigs.k8s.io/yaml"
)

func TestRconLabel(t *testing.T) {
	b, err := os.ReadFile("../../rcon-label.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var pol policy
	if err := yaml.Unmarshal(b, &pol); err != nil {
		t.Fatal(err)
	}
	es, err := environment.MustBaseEnvSet(version.MajorMinor(1, 34), true).Extend(environment.VersionedOptions{IntroducedVersion: version.MajorMinor(1, 34), EnvOptions: []cel.EnvOption{
		cel.Variable("object", cel.DynType), cel.Variable("variables", cel.DynType)}})
	if err != nil {
		t.Fatal(err)
	}
	env, err := es.Env(environment.StoredExpressions)
	if err != nil {
		t.Fatal(err)
	}
	const label = "minecraft.lan/rcon"
	const repo = "forge/repository"
	cases := []struct {
		name   string
		ns     string
		labels map[string]any
		admit  bool
	}{
		{"the gateway's namespace carries it", "oyecalli", map[string]any{label: "true", repo: "oyecalli"}, true},
		{"the gateway's name without the repository label", "oyecalli", map[string]any{label: "true"}, false},
		{"the gateway's name with another repository", "oyecalli", map[string]any{label: "true", repo: "other"}, false},
		{"another namespace with the repository label", "other", map[string]any{label: "true", repo: "oyecalli"}, false},
		{"a namespace named like the gateway's", "oyecalli-2", map[string]any{label: "true", repo: "oyecalli"}, false},
		{"another namespace with another value", "x", map[string]any{label: "false"}, false},
		{"another namespace with no labels", "x", nil, true},
		{"the gateway's namespace without the label", "oyecalli", map[string]any{repo: "oyecalli"}, true},
		{"a look-alike label", "x", map[string]any{"minecraft.lan/rcons": "true"}, true},
	}
	for _, c := range cases {
		meta := map[string]any{"name": c.ns}
		if c.labels != nil {
			meta["labels"] = c.labels
		}
		in := map[string]any{"object": map[string]any{"metadata": meta}}
		vars := map[string]any{}
		in["variables"] = vars
		for _, v := range pol.Spec.Variables {
			vars[v.Name] = eval(t, env, v.Expression, in)
		}
		got := true
		for _, v := range pol.Spec.Validations {
			got = got && eval(t, env, v.Expression, in).(bool)
		}
		if got != c.admit {
			t.Errorf("%s: admitted=%v want %v", c.name, got, c.admit)
		}
	}
}
