package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/trouble-agent/mischief/internal/profile/findingschema"
	"github.com/trouble-agent/mischief/internal/sanction"
)

func TestProfileErrnoCLI(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses EACCES")
	}
	if _, err := exec.LookPath("cc"); err != nil {
		t.Skip("cc unavailable")
	}
	t.Setenv(sanction.EnvSanction, "1")
	writeHealthyLoad(t)
	dir := t.TempDir()
	bin := filepath.Join(dir, "victim")
	cmd := exec.Command("cc", "-O2", "-DSWALLOW", "-o", bin, filepath.Join("..", "..", "internal", "profile", "testdata", "errno-victim.c"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("cc: %v: %s", err, out)
	}
	code, stdout := captureStdout(t, func() int {
		return run([]string{"profile", "run", "linux/error-handling", "--target", bin, "--json", "--dir", filepath.Join(dir, "runs")})
	})
	if code != 1 {
		t.Fatalf("exit=%d stdout=%s", code, stdout)
	}
	var f struct {
		Schema  string            `json:"schema"`
		Profile string            `json:"profile"`
		Outcome string            `json:"outcome"`
		Cause   string            `json:"cause_class"`
		Steps   []json.RawMessage `json:"steps"`
	}
	if err := json.Unmarshal([]byte(stdout), &f); err != nil {
		t.Fatalf("not exactly one JSON document: %v", err)
	}
	if f.Schema != "mischief.finding/v1" || f.Profile != "linux/error-handling" || f.Outcome != "failed" || f.Cause != "error-handling:errno-swallowed" || len(f.Steps) != 5 {
		t.Fatalf("finding=%+v", f)
	}
	// The finding document must satisfy the shipped JSON Schema
	// (catalog/profiles/finding-schema.v1.json). The gate is the
	// repository's own in-Go validator (internal/profile/findingschema) —
	// the identical gate internal/profile's schema tests run — so the test
	// needs no ambient python+jsonschema install, which no clean machine is
	// promised to have. The validator enforces the same schema document
	// (draft-07, required/types/const/enum/$ref), so coverage is unchanged.
	doc, err := findingschema.Load()
	if err != nil {
		t.Fatalf("load finding schema: %v", err)
	}
	violations, err := findingschema.ValidateJSON(doc, []byte(stdout))
	if err != nil {
		t.Fatalf("schema validation: %v", err)
	}
	if len(violations) > 0 {
		t.Fatalf("finding violates the schema: %s", strings.Join(violations, "; "))
	}
}
