// QA-MISCHIEF-008: the repo-declared QA serve contract.
//
// The fleet QA battery (~/.hermes/scripts/bunker-qa.sh, host infra) derives a
// repo's start command from its shape. For a go.mod repo with cmd/<module> it
// runs `go run ./cmd/<module>` with NO subcommand — for mischief that used to
// print the usage banner and exit 2, so the ui-probe cell could only record
// "start command is not a long-running server" and never exercised the
// documented `serve` daemon, its run dir, or its metrics surface.
//
// The contract is deliberately env-gated and additive:
//
//	MISCHIEF_QA_SERVE=1    the no-argument invocation runs `serve`
//	MISCHIEF_QA_RUN_DIR    the isolated run dir (default <cwd>/.mischief-qa-run)
//
// scripts/bunker-qa-mischief.sh exports both (plus BUNKER_QA_UI_PORTS naming
// the port the metrics listener binds), so the battery's probe starts the real
// daemon against a scratch run dir instead of grading a usage banner. With the
// variable unset the CLI keeps its unchanged usage/exit-2 behaviour — this is
// a QA contract, not a change to the operator surface.
package main

import (
	"path/filepath"
	"strings"
)

const (
	// qaServeEnv enables the no-argument serve route (exact value "1").
	qaServeEnv = "MISCHIEF_QA_SERVE"
	// qaRunDirEnv names the isolated run dir the QA serve route owns.
	qaRunDirEnv = "MISCHIEF_QA_RUN_DIR"
	// qaDefaultRunDir is used when the wrapper does not name one.
	qaDefaultRunDir = ".mischief-qa-run"
)

// qaServeArgs maps an argument list to the serve verb when the QA contract is
// armed. It is pure apart from the injected getenv/getwd so the routing is
// testable without starting a daemon: ok is false for any real verb, for an
// unset variable, and for every value other than "1".
func qaServeArgs(args []string, getenv func(string) string, getwd func() (string, error)) ([]string, bool) {
	if len(args) != 0 {
		return nil, false
	}
	if strings.TrimSpace(getenv(qaServeEnv)) != "1" {
		return nil, false
	}
	dir := strings.TrimSpace(getenv(qaRunDirEnv))
	if dir == "" {
		dir = qaDefaultRunDir
		if wd, err := getwd(); err == nil && wd != "" {
			dir = filepath.Join(wd, qaDefaultRunDir)
		}
	}
	return []string{"serve", "--dir", dir}, true
}
