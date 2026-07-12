package model

import (
	"testing"

	"gopkg.in/yaml.v3"
	"pgregory.net/rapid"
)

// Verifies: SPEC-051
//
// Plain refs (no ": " in the heading) survive a Marshal -> UnmarshalYAML
// round-trip through RefList unchanged: order and contents are preserved.
func TestRefListScalarRoundTripProperty(t *testing.T) {
	// Charset excludes ": " and whitespace so YAML keeps each ref a scalar;
	// this exercises the sequence and ScalarNode paths of refFromNode.
	refGen := rapid.StringMatching(`[A-Za-z0-9_/#.\-]{1,24}`)
	rapid.Check(t, func(rt *rapid.T) {
		refs := rapid.SliceOf(refGen).Draw(rt, "refs")
		data, err := yaml.Marshal(refs)
		if err != nil {
			rt.Fatalf("marshal: %v", err)
		}
		var got RefList
		if err := yaml.Unmarshal(data, &got); err != nil {
			rt.Fatalf("unmarshal %q: %v", data, err)
		}
		if len(got) != len(refs) {
			rt.Fatalf("length: got %d want %d (yaml=%q)", len(got), len(refs), data)
		}
		for i := range refs {
			if got[i] != refs[i] {
				rt.Fatalf("ref %d: got %q want %q", i, got[i], refs[i])
			}
		}
	})
}

// Verifies: SPEC-051
//
// A ref whose heading contains ": " is written unquoted in hand-authored
// YAML as a single-key mapping (e.g. `- doc.md#Phase 1: MVP`). RefList must
// restore it to the "key: value" scalar. This exercises the MappingNode
// branch of refFromNode, which the marshalled form never reaches (yaml
// quotes such scalars).
func TestRefListMappingRestorationProperty(t *testing.T) {
	// Alphanumerics with only interior spaces: no leading/trailing space and
	// no YAML indicator characters, so the raw item stays a single-key
	// mapping rather than a comment or flow collection. The scalar test above
	// already covers refs containing '#', '/', '.', etc.
	frag := rapid.StringMatching(`[A-Za-z0-9]([A-Za-z0-9 ]{0,18}[A-Za-z0-9])?`)
	rapid.Check(t, func(rt *rapid.T) {
		left := frag.Draw(rt, "left")
		right := frag.Draw(rt, "right")
		raw := "- " + left + ": " + right + "\n"
		var got RefList
		if err := yaml.Unmarshal([]byte(raw), &got); err != nil {
			rt.Fatalf("unmarshal %q: %v", raw, err)
		}
		want := left + ": " + right
		if len(got) != 1 || got[0] != want {
			rt.Fatalf("got %#v want [%q] (yaml=%q)", []string(got), want, raw)
		}
	})
}
