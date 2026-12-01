package profile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/trouble-agent/mischief/internal/profile/findingschema"
)

// finding_schema_test.go — the finding document's SCHEMA gate.
//
// The finding (internal/profile/finding.go) is the whole contract with the
// agent on the other end. This test pins that contract to a versioned JSON
// Schema (catalog/profiles/finding-schema.v1.json) so the two cannot drift:
// findings produced by the REAL emitter shape validate, malformed documents
// refuse, and the closed cause_class vocabulary stays closed.
//
// The validation itself lives in internal/profile/findingschema — the
// extracted in-Go validator this package and the CLI tests
// (cmd/mischief/profile_errno_test.go) share, so there is ONE gate over the
// schema document instead of a test-local copy that could drift from it. No
// third-party JSON Schema dependency is added to go.mod.

// mustLoadSchema loads the shipped schema document through the shared
// validator package (which pins draft-07 and the object root type).
func mustLoadSchema(t *testing.T) map[string]any {
	t.Helper()
	doc, err := findingschema.Load()
	if err != nil {
		t.Fatalf("load finding schema: %v", err)
	}
	return doc
}

func mustValidate(t *testing.T, doc map[string]any, name string, instance any) {
	t.Helper()
	if errs := findingschema.Validate(doc, instance); len(errs) > 0 {
		t.Fatalf("%s: finding refused by schema: %s", name, strings.Join(errs, "; "))
	}
}

func mustRefuse(t *testing.T, doc map[string]any, name string, instance any, want string) {
	t.Helper()
	errs := findingschema.Validate(doc, instance)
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

// decodeInstance rounds a Finding through its real wire format: the emitter's
// JSON() (indented, trailing newline) is the only bytes the CLI writes, so
// that is what the schema must judge.
func decodeInstance(t *testing.T, f *Finding) map[string]any {
	t.Helper()
	b, err := f.JSON()
	if err != nil {
		t.Fatalf("Finding.JSON: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("unmarshal finding document: %v", err)
	}
	return doc
}

// corpusCauseVocabulary derives the run's actual cause_class vocabulary from
// the shipped corpus: load every catalog profile and collect the classes each
// one declares in its cause_classes block (referential integrity at
// internal/profile/profile.go Parse guarantees a finding can only carry a
// class declared here).
func corpusCauseVocabulary(t *testing.T, repoRoot string) map[string]bool {
	t.Helper()
	dir := filepath.Join(repoRoot, "catalog", "profiles")
	ids, err := List(dir)
	if err != nil {
		t.Fatalf("List(corpus): %v", err)
	}
	if len(ids) == 0 {
		t.Fatalf("no profiles under %s", dir)
	}
	vocab := map[string]bool{}
	for _, id := range ids {
		class, name, err := SplitID(id)
		if err != nil {
			t.Fatalf("SplitID(%q): %v", id, err)
		}
		p, _, err := Load(dir, class, name)
		if err != nil {
			t.Fatalf("Load(%s): %v", id, err)
		}
		for cls := range p.CauseClasses {
			vocab[cls] = true
		}
	}
	return vocab
}

// schemaCauseEnum reads the closed vocabulary the schema itself declares: the
// enum present at both places cause_class is referenced (root and step).
func schemaCauseEnum(t *testing.T, doc map[string]any) []any {
	t.Helper()
	defs, _ := doc["definitions"].(map[string]any)
	cc, ok := defs["cause_class"].(map[string]any)
	if !ok {
		t.Fatalf("schema has no definitions.cause_class")
	}
	list, ok := cc["enum"].([]any)
	if !ok || len(list) == 0 {
		t.Fatalf("definitions.cause_class declares no closed enum")
	}
	return list
}

// emitShapeFixtures builds one finding per outcome using the exact document
// type the executor emits (internal/profile/finding.go Finding/StepFinding),
// mirroring the assembly rules in executor.go Run/runStep/applyRunCause:
// failed steps carry cause_class + hint from the profile's cause_classes and
// the first failure is lifted to the run; inconclusive steps name a reason.
func emitShapeFixtures() map[string]*Finding {
	witness := func() *Witness {
		return &Witness{Kind: "external", Source: "parent probe after child exit", Evidence: "size 12 of 12 bytes (ls: 12)"}
	}
	passedStep := StepFinding{
		ID:            "short-write-append",
		Fault:         FaultRef{ID: "S-004", Name: "short-write", Backend: "shim", Tier: "L1", Params: map[string]string{"fraction": "0.5", "budget": "1"}},
		InjectedAt:    "2026-11-23T10:00:00Z",
		Landed:        true,
		LandedWitness: witness(),
		Probe:         &ProbeResult{Name: "payload-complete", Expected: "every requested byte on the file", Observed: "12 of 12 bytes", Passed: true},
		Detached:      witness(),
		Outcome:       OutcomePassed,
		DurationMS:    12,
	}
	failedStep := passedStep
	failedStep.Probe = &ProbeResult{Name: "payload-complete", Expected: "every requested byte on the file", Observed: "6 of 12 bytes", Passed: false}
	failedStep.Outcome = OutcomeFailed
	failedStep.CauseClass = "storage:silent-short-write"
	failedStep.Hint = "loop on a short write: every write must advance by the returned count."
	inconclusiveStep := StepFinding{
		ID:         "short-write-append",
		Fault:      FaultRef{},
		Landed:     false,
		Outcome:    OutcomeInconclusive,
		Reason:     "requirements not met — cc: no C compiler on PATH",
		DurationMS: 3,
	}
	requires := []RequirementResult{
		{Requirement: "cc", Met: true, Detail: "cc -> /usr/bin/cc"},
	}
	common := func() *Finding {
		return &Finding{
			Schema:         FindingSchemaV1,
			Profile:        "storage/short-write",
			ProfileClass:   "storage",
			ProfileVersion: "1.0.0",
			RunID:          "run-abcdef123456",
			RunDir:         "/tmp/mischief-run/abcdef123456",
			Seed:           7,
			Target:         TargetInfo{Kind: "scratch", Selector: "scratch:/tmp/mischief/mischief-profile-target", Path: "/tmp/mischief/mischief-profile-target"},
			Requires:       requires,
			Steps:          []StepFinding{passedStep},
			Outcome:        OutcomePassed,
			StartedAt:      "2026-11-23T10:00:00Z",
			FinishedAt:     "2026-11-23T10:00:01Z",
			Reproduce:      "mischief profile storage/short-write --target scratch:/tmp/mischief/mischief-profile-target --seed 7",
		}
	}
	passed := common()
	failed := common()
	failed.Steps = []StepFinding{failedStep}
	failed.Outcome = OutcomeFailed
	failed.CauseClass = failedStep.CauseClass
	failed.Hint = failedStep.Hint
	inconclusive := common()
	inconclusive.Requires = []RequirementResult{{Requirement: "cc", Met: false, Detail: "cc: not on PATH"}}
	inconclusive.Steps = []StepFinding{inconclusiveStep}
	inconclusive.Outcome = OutcomeInconclusive
	inconclusive.Reason = inconclusiveStep.Reason
	return map[string]*Finding{
		"passed":       passed,
		"failed":       failed,
		"inconclusive": inconclusive,
	}
}

// TestFindingSchemaAcceptsEmitterShape: one fixture per outcome, marshalled
// through the emitter's own JSON(), validates clean against the schema.
func TestFindingSchemaAcceptsEmitterShape(t *testing.T) {
	doc := mustLoadSchema(t)
	for name, f := range emitShapeFixtures() {
		// Premise: the fixture's schema token, outcome vocabulary and (for a
		// failure) cause_class are the real constants the code emits — the
		// test judges the actual wire shape, not a lookalike.
		if f.Schema != FindingSchemaV1 {
			t.Fatalf("%s: fixture schema token %q, want the emitter constant", name, f.Schema)
		}
		mustValidate(t, doc, name, decodeInstance(t, f))
	}
}

// TestFindingSchemaRefusesMalformed pins the rejection arms: a wrong outcome
// value, a missing required field, and a type violation all refuse — with
// errors that name why.
func TestFindingSchemaRefusesMalformed(t *testing.T) {
	doc := mustLoadSchema(t)
	base := decodeInstance(t, emitShapeFixtures()["passed"])

	wrongOutcome := cloneDoc(base)
	wrongOutcome["outcome"] = "ok" // the fourth value must not exist
	mustRefuse(t, doc, "wrong outcome", wrongOutcome, `not in enum`)

	missingReproduce := cloneDoc(base)
	delete(missingReproduce, "reproduce")
	mustRefuse(t, doc, "missing reproduce", missingReproduce, `missing required field "reproduce"`)

	missingSteps := cloneDoc(base)
	delete(missingSteps, "steps")
	mustRefuse(t, doc, "missing steps", missingSteps, `missing required field "steps"`)

	badTargetType := cloneDoc(base)
	badTargetType["target"] = "scratch:/tmp/x"
	mustRefuse(t, doc, "target type", badTargetType, `type string, want object`)

	badStepOutcome := cloneDoc(base)
	badStepOutcome["steps"].([]any)[0].(map[string]any)["outcome"] = 5
	mustRefuse(t, doc, "step outcome type", badStepOutcome, `not in enum`)
}

// TestFindingSchemaCauseVocabularyIsClosed derives the shipped cause_class
// vocabulary from the corpus (the same referential integrity the loader enforces)
// and proves the schema's enum says exactly that: nothing missing, nothing extra.
// A finding carrying an undocumented class is refused.
func TestFindingSchemaCauseVocabularyIsClosed(t *testing.T) {
	doc := mustLoadSchema(t)
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	vocab := corpusCauseVocabulary(t, repoRootFrom(wd))
	enum := schemaCauseEnum(t, doc)

	// Premise: the corpus does declare a vocabulary — an empty derivation
	// would make this test a no-op tautology.
	if len(vocab) == 0 {
		t.Fatal("shipped corpus declares no cause_classes; cannot prove closure")
	}
	if len(enum) != len(vocab) {
		t.Fatalf("schema cause_class enum has %d values, corpus declares %d: enum=%v corpus=%v",
			len(enum), len(vocab), enum, vocab)
	}
	for _, e := range enum {
		cls, ok := e.(string)
		if !ok {
			t.Fatalf("schema cause_class enum entry %v is not a string", e)
		}
		if !vocab[cls] {
			t.Fatalf("schema cause_class enum documents undeclared class %q", cls)
		}
	}
	for cls := range vocab {
		found := false
		for _, e := range enum {
			if e == cls {
				found = true
			}
		}
		if !found {
			t.Fatalf("corpus-declared cause class %q missing from schema enum %v", cls, enum)
		}
	}

	// A finding with an UNDOCUMENTED cause_class must refuse, at the run
	// level and on the step that carries it.
	invalid := "test:undeclared-class"
	f := emitShapeFixtures()["failed"]
	want := decodeInstance(t, f)
	want["cause_class"] = invalid
	mustRefuse(t, doc, "undocumented run cause_class", want, invalid)
	step := want["steps"].([]any)[0].(map[string]any)
	step["cause_class"] = invalid
	mustRefuse(t, doc, "undocumented step cause_class", want, invalid)
}

// TestFindingSchemaPassedRunCarriesNoCause pins the vocabulary's ABSENCE side:
// a passed run's document has cause_class and hint absent entirely, and the
// schema still accepts it — closure means the closed set, not mandatory failure.
func TestFindingSchemaPassedRunCarriesNoCause(t *testing.T) {
	doc := mustLoadSchema(t)
	passed := decodeInstance(t, emitShapeFixtures()["passed"])
	if _, ok := passed["cause_class"]; ok {
		t.Fatal("passed run document carries cause_class")
	}
	if _, ok := passed["hint"]; ok {
		t.Fatal("passed run document carries hint")
	}
	mustValidate(t, doc, "passed", passed)
}

// repoRootFrom walks up from start until a go.mod is found, mirroring
// internal/catalog's ancestor-walk repo-root resolution.
func repoRootFrom(start string) string {
	dir := start
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return start
		}
		dir = parent
	}
}

// cloneDoc returns an independent copy of a decoded finding document so a
// mutation cannot bleed into sibling arms.
func cloneDoc(in map[string]any) map[string]any {
	b, err := json.Marshal(in)
	if err != nil {
		panic(err)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		panic(err)
	}
	return out
}
