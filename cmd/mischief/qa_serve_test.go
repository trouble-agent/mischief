// QA-MISCHIEF-008: the repo-declared QA serve contract.
//
// The defect these tests pin: the fleet QA battery derives its start command
// from the repo shape, so a go.mod repo with cmd/mischief is started as
// `go run ./cmd/mischief` with NO subcommand — a usage banner and exit 2, which
// the ui-probe cell could only record as "start command is not a long-running
// server". The fix is an env-gated route (qa_serve.go) plus the wrapper
// exports that arm it; both are asserted here, so deleting either half of the
// contract fails the suite instead of quietly reverting the battery to grading
// a usage banner.
package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stubEnv(kv map[string]string, wd string) (func(string) string, func() (string, error)) {
	getenv := func(k string) string { return kv[k] }
	getwd := func() (string, error) { return wd, nil }
	return getenv, getwd
}

// Unarmed is the operator surface: no subcommand still means usage + exit 2.
func TestQAServeArgsUnarmed(t *testing.T) {
	for _, val := range []string{"", "0", "true", "yes", " off "} {
		getenv, getwd := stubEnv(map[string]string{qaServeEnv: val}, "/repo")
		if args, ok := qaServeArgs(nil, getenv, getwd); ok || args != nil {
			t.Fatalf("%s=%q must not arm the serve route (args=%v ok=%v)", qaServeEnv, val, args, ok)
		}
	}
}

// Armed: no arguments routes to the serve verb against an isolated run dir.
func TestQAServeArgsArmedDefaultsToWorkdirRunDir(t *testing.T) {
	getenv, getwd := stubEnv(map[string]string{qaServeEnv: "1"}, "/repo")
	args, ok := qaServeArgs(nil, getenv, getwd)
	if !ok {
		t.Fatalf("%s=1 must arm the serve route", qaServeEnv)
	}
	want := filepath.Join("/repo", qaDefaultRunDir)
	if len(args) != 3 || args[0] != "serve" || args[1] != "--dir" || args[2] != want {
		t.Fatalf("got %v, want [serve --dir %s]", args, want)
	}
}

// An explicit run dir wins, so a caller can keep the daemon out of the repo.
func TestQAServeArgsHonoursExplicitRunDir(t *testing.T) {
	getenv, getwd := stubEnv(map[string]string{qaServeEnv: "1", qaRunDirEnv: "/scratch/mischief-qa"}, "/repo")
	args, ok := qaServeArgs(nil, getenv, getwd)
	if !ok || len(args) != 3 || args[2] != "/scratch/mischief-qa" {
		t.Fatalf("got %v (ok=%v), want [serve --dir /scratch/mischief-qa]", args, ok)
	}
}

// A real verb is never rewritten, even with the contract armed.
func TestQAServeArgsNeverRewritesRealVerbs(t *testing.T) {
	getenv, getwd := stubEnv(map[string]string{qaServeEnv: "1"}, "/repo")
	for _, verb := range []string{"status", "revert", "doctor", "version"} {
		if args, ok := qaServeArgs([]string{verb}, getenv, getwd); ok || args != nil {
			t.Fatalf("%q must reach its own verb (args=%v ok=%v)", verb, args, ok)
		}
	}
}

// The no-argument CLI with the contract DISARMED keeps exit 2 (usage).
func TestRunNoArgsUnarmedKeepsUsageExit(t *testing.T) {
	t.Setenv(qaServeEnv, "")
	if got := run(nil); got != 2 {
		t.Fatalf("run(nil) with %s unset = %d, want 2 (usage)", qaServeEnv, got)
	}
}

// The wrapper is the other half of the contract: it must export every knob the
// route and the harness depend on, or the battery silently reverts to grading
// a usage banner.
func TestBunkerQAWrapperDeclaresServeContract(t *testing.T) {
	path := filepath.Join("..", "..", "scripts", "bunker-qa-mischief.sh")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	text := string(body)
	for _, want := range []string{
		"MISCHIEF_QA_SERVE=",
		"MISCHIEF_QA_RUN_DIR=",
		"MISCHIEFD_METRICS_ADDR=",
		"BUNKER_QA_UI_PORTS=",
		// The port must be ALLOCATED, not assumed: a fixed default collides on
		// a busy agent, and a metrics-bind refusal is deliberately non-fatal in
		// the daemon, so a collision leaves a live process with no HTTP surface.
		"mischief_qa_free_port",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("%s does not export %q (QA-MISCHIEF-008 contract)", path, want)
		}
	}
	// The ports the harness probes must include the metrics port the wrapper
	// binds, else a live daemon is still graded "no probed port answered".
	if strings.Contains(text, "BUNKER_QA_UI_PORTS") {
		var line string
		for _, l := range strings.Split(text, "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), "export BUNKER_QA_UI_PORTS=") {
				line = l
			}
		}
		if !strings.Contains(line, "MISCHIEF_QA_PORT") {
			t.Fatalf("BUNKER_QA_UI_PORTS must derive from MISCHIEF_QA_PORT: %q", line)
		}
	}
}
