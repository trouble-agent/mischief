package findingschema

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// findingschema_test.go — the extracted schema gate's own focused suite.
//
// The validator moved here so internal/profile's schema tests and the CLI's
// errno test (cmd/mischief/profile_errno_test.go) exercise ONE gate instead
// of a test-local copy. These tests pin the vocabulary the validator claims
// to enforce — $ref resolution, type, const, enum, required, properties,
// items — against the SHIPPED schema document, with hand-built fixtures that
// do not depend on the parent package (no import cycle, the package stays
// standalone).

// validFinding is a minimal finding document with every root-required field
// and one step carrying fault, landing witness, probe, detach witness and a
// real cause_class — i.e. every definition in the schema exercised at least
// once through its $ref.
func validFinding(t *testing.T) map[string]any {
	t.Helper()
	b := []byte(`{
	  "schema": "mischief.finding/v1",
	  "profile": "storage/short-write",
	  "profile_class": "storage",
	  "profile_version": "1.0.0",
	  "run_id": "run-abcdef123456",
	  "run_dir": "/tmp/mischief-run/abcdef123456",
	  "seed": 7,
	  "target": {"kind": "scratch", "selector": "scratch:/tmp/mischief/mischief-profile-target", "path": "/tmp/mischief/mischief-profile-target"},
	  "requires": [{"requirement": "cc", "met": true, "detail": "cc -> /usr/bin/cc"}],
	  "steps": [{
	    "id": "short-write-append",
	    "fault": {"id": "S-004", "name": "short-write", "backend": "shim", "tier": "L1", "params": {"fraction": "0.5", "budget": "1"}},
	    "injected_at": "2026-11-23T10:00:00Z",
	    "landed": true,
	    "landed_witness": {"kind": "external", "source": "parent probe after child exit", "evidence": "size 12 of 12 bytes"},
	    "probe": {"name": "payload-complete", "expected": "every requested byte on the file", "observed": "12 of 12 bytes", "passed": true},
	    "detached": {"kind": "injector", "source": "control re-run", "evidence": "the next write applied all 32 bytes"},
	    "outcome": "passed",
	    "duration_ms": 12
	  }],
	  "outcome": "passed",
	  "started_at": "2026-11-23T10:00:00Z",
	  "finished_at": "2026-11-23T10:00:01Z",
	  "reproduce": "mischief profile storage/short-write --target scratch:/tmp/mischief/mischief-profile-target --seed 7"
	}`)
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("fixture: %v", err)
	}
	return doc
}

func TestSchemaPathResolvesFromPackageDir(t *testing.T) {
	path, err := SchemaPath()
	if err != nil {
		t.Fatalf("SchemaPath: %v", err)
	}
	// The test's cwd is this package dir, well below the repo root: resolving
	// the document proves the ancestor walk works from any depth.
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("resolved schema %s: %v", path, err)
	}
	if filepath.Base(path) != "finding-schema.v1.json" {
		t.Fatalf("resolved path = %q", path)
	}
	if !strings.Contains(path, filepath.Join("catalog", "profiles")) {
		t.Fatalf("resolved path %q is not the shipped corpus document", path)
	}
}

func TestLoadPinsDraftAndRoot(t *testing.T) {
	doc, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if s, _ := doc["$schema"].(string); s != "http://json-schema.org/draft-07/schema#" {
		t.Fatalf("loaded $schema = %q, want draft-07", s)
	}
	if s, _ := doc["type"].(string); s != "object" {
		t.Fatalf("loaded root type = %v, want object", doc["type"])
	}
	defs, _ := doc["definitions"].(map[string]any)
	if _, ok := defs["cause_class"]; !ok {
		t.Fatal("loaded schema has no definitions.cause_class")
	}
}

func TestLoadFromRejectsWrongDraft(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "schema.json")
	if err := os.WriteFile(path, []byte(`{"$schema":"http://json-schema.org/draft-2020-12/schema#","type":"object"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFrom(path); err == nil {
		t.Fatal("LoadFrom accepted a non-draft-07 schema document")
	}
}

func TestValidateAcceptsWellFormedFinding(t *testing.T) {
	doc, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if errs := Validate(doc, validFinding(t)); len(errs) > 0 {
		t.Fatalf("well-formed finding refused: %s", strings.Join(errs, "; "))
	}
}

func TestValidateRefusesMalformed(t *testing.T) {
	doc, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	refuse := func(name string, mutate func(map[string]any), want string) {
		t.Helper()
		v := validFinding(t)
		mutate(v)
		errs := Validate(doc, v)
		if len(errs) == 0 {
			t.Fatalf("%s: malformed finding accepted — want refusal naming %q", name, want)
		}
		for _, e := range errs {
			if strings.Contains(e, want) {
				return
			}
		}
		t.Fatalf("%s: refusal does not name %q: %s", name, want, strings.Join(errs, "; "))
	}

	refuse("wrong outcome", func(v map[string]any) { v["outcome"] = "ok" }, `not in enum`)
	refuse("missing required field", func(v map[string]any) { delete(v, "reproduce") }, `missing required field "reproduce"`)
	refuse("target type", func(v map[string]any) { v["target"] = "scratch:/tmp/x" }, `type string, want object`)
	refuse("const schema token", func(v map[string]any) { v["schema"] = "mischief.finding/v2" }, `want const mischief.finding/v1`)
	refuse("unknown cause_class", func(v map[string]any) { v["outcome"] = "failed"; v["cause_class"] = "test:undeclared-class" }, `not in enum`)
	refuse("step outcome type", func(v map[string]any) { v["steps"].([]any)[0].(map[string]any)["outcome"] = 5 }, `not in enum`)
	refuse("step outcome vocabulary", func(v map[string]any) { v["steps"].([]any)[0].(map[string]any)["outcome"] = "ok" }, `not in enum`)
	refuse("witness kind vocabulary", func(v map[string]any) {
		v["steps"].([]any)[0].(map[string]any)["landed_witness"].(map[string]any)["kind"] = "vibes"
	}, `not in enum`)
	refuse("fault missing required key", func(v map[string]any) {
		delete(v["steps"].([]any)[0].(map[string]any)["fault"].(map[string]any), "tier")
	}, `missing required field "tier"`)
	refuse("seed not an integer", func(v map[string]any) { v["seed"] = 7.5 }, `type number, want integer`)
	refuse("requires item type", func(v map[string]any) { v["requires"] = []any{"cc"} }, `type string, want object`)
}

func TestValidateRefusesUnresolvedRef(t *testing.T) {
	sch := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"x": map[string]any{"$ref": "#/definitions/absent"},
		},
		"definitions": map[string]any{},
	}
	errs := Validate(sch, map[string]any{"x": map[string]any{}})
	if len(errs) == 0 || !strings.Contains(strings.Join(errs, "; "), `does not resolve`) {
		t.Fatalf("unresolved $ref not refused: %v", errs)
	}
}

func TestValidateJSON(t *testing.T) {
	doc, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	b, err := json.Marshal(validFinding(t))
	if err != nil {
		t.Fatal(err)
	}
	errs, err := ValidateJSON(doc, b)
	if err != nil {
		t.Fatalf("ValidateJSON: %v", err)
	}
	if len(errs) != 0 {
		t.Fatalf("wire bytes refused: %s", strings.Join(errs, "; "))
	}
	if _, err := ValidateJSON(doc, []byte(`{not json`)); err == nil {
		t.Fatal("ValidateJSON accepted undecodable bytes")
	}
}
