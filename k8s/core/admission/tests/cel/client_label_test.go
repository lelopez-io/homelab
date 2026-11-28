// Runs client-label.yaml through the API server's CEL environment.
package celtest

import (
	"os"
	"testing"

	"github.com/google/cel-go/cel"
	"k8s.io/apimachinery/pkg/util/version"
	"k8s.io/apiserver/pkg/cel/environment"
	"sigs.k8s.io/yaml"
)

func TestClientLabel(t *testing.T) {
	b, err := os.ReadFile("../../client-label.yaml")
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
	const label = "minecraft.lan/client"
	cases := []struct {
		name   string
		ns     string
		labels map[string]any
		admit  bool
	}{
		{"approved namespace carries it", "oyemati", map[string]any{label: "true"}, true},
		{"the proof's namespace carries it", "mc-net-proof", map[string]any{label: "true"}, true},
		{"a namespace named like the proof's", "mc-net-proof-2", map[string]any{label: "true"}, false},
		{"other namespace carries it", "other", map[string]any{label: "true"}, false},
		{"other namespace carries it with another value", "x", map[string]any{label: "false"}, false},
		{"other namespace with no labels", "x", nil, true},
		{"other namespace with other labels", "x", map[string]any{"forge/repository": "r"}, true},
		{"a look-alike label", "x", map[string]any{"minecraft.lan/clients": "true"}, true},
		{"approved namespace with no label", "oyemati", nil, true},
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
