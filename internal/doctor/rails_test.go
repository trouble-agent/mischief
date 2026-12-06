// Rails self-check tests (MSF-014 deliverable 6): the doctor's
// sanction-marker, load-gate and scope-ladder arms, and the report's
// deterministic render over them.
//
// ch:trace row=MSF-014 spec=docs/prd/mischief-v0.1.md evidence=cmd/mischief/ + Makefile witness=none:no-live-target-run-in-worktree
package doctor

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/trouble-agent/mischief/internal/catalog"
	"github.com/trouble-agent/mischief/internal/rails"
	"github.com/trouble-agent/mischief/internal/sanction"
)

// railsCatalog builds the two-descriptor synthetic catalog the ladder arm
// needs (d-002 carries a declared-but-unavailable NET_ADMIN capability, the
// same shape testCatalog in doctor_test.go pins).
func railsCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	dir := t.TempDir()
	desc := `id: D-001
name: rails-test-none
what: inject nothing (rails arm fixture)
breaks: nothing
params: {mode: str}
landed_proof: {kind: test, check: "always"}
inverse: {action: noop}
capability: none
tier: L1
backend: helper
maturity: planned
`
	descNet := strings.Replace(desc, "D-001", "D-002", 1)
	descNet = strings.Replace(descNet, "capability: none", "capability: NET_ADMIN", 1)
	descNet = strings.Replace(descNet, "tier: L1", "tier: L2", 1)
	for name, body := range map[string]string{"d-001.yaml": desc, "d-002.yaml": descNet} {
		if err := osWriteFile(dir+"/"+name, []byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	cat, err := catalog.LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return cat
}

// TestRailsSelfChecksGreenOnSanctionedHost: with the sanction seam pinned
// to admit and the load seam pinned to a healthy reading, all three rails
// rows report OK with a measured detail, in PRD §7's rail order.
func TestRailsSelfChecksGreenOnSanctionedHost(t *testing.T) {
	restoreSanction := pinSanction(t, nil)
	defer restoreSanction()
	restoreLoad := pinLoad(t, railsReading{load1: 0.42, load5: 0.31, psi: 3.2})
	defer restoreLoad()

	rep := &Report{}
	RunRailsSelfChecks(rep, railsCatalog(t))
	if len(rep.Rails) != 3 {
		t.Fatalf("rails rows: %d, want 3", len(rep.Rails))
	}
	wantOrder := []string{"sanction_marker", "load_gate", "scope_ladder"}
	for i, w := range wantOrder {
		if rep.Rails[i].Check != w {
			t.Fatalf("rails row %d = %s, want %s (PRD §7 rail order)", i, rep.Rails[i].Check, w)
		}
		if !rep.Rails[i].OK {
			t.Fatalf("rails row %s failed on a sanctioned host: %s", w, rep.Rails[i].Detail)
		}
	}
	// the load row must name its measured numbers (AC-8's evidence rule)
	if !strings.Contains(rep.Rails[1].Detail, "0.42") {
		t.Fatalf("load row does not name the measured loadavg: %s", rep.Rails[1].Detail)
	}
}

// TestRailsSelfChecksSanctionFailNamesHost: an unsanctioned host fails the
// sanction row with the gate's full message (host + missing halves), and
// the other rows still report (a fail never aborts the report).
func TestRailsSelfChecksSanctionFailNamesHost(t *testing.T) {
	restore := pinSanction(t, errSanctionRefusal)
	defer restore()
	restoreLoad := pinLoad(t, railsReading{load1: 0.5, load5: 0.4, psi: 1})
	defer restoreLoad()

	rep := &Report{}
	RunRailsSelfChecks(rep, railsCatalog(t))
	san := rep.Rails[0]
	if san.OK {
		t.Fatal("sanction row reports OK on an unsanctioned host")
	}
	if !strings.Contains(san.Detail, "not sanctioned") || !strings.Contains(san.Detail, "devHostA") {
		t.Fatalf("sanction fail does not name host + reason: %s", san.Detail)
	}
	if !rep.Rails[1].OK || !rep.Rails[2].OK {
		t.Fatalf("a sanction fail must not abort the other rails rows: %+v", rep.Rails)
	}
	// render: the FAIL is visible, named
	out := Render(rep)
	if !bytes.Contains(out, []byte("FAIL")) || !bytes.Contains(out, []byte("sanction_marker")) {
		t.Fatalf("render does not name the failing sanction row:\n%s", out)
	}
}

// TestRailsSelfChecksLoadGateBreach: a reading at/over a threshold fails
// the load row with the measured-vs-gate numbers (AC-8).
func TestRailsSelfChecksLoadGateBreach(t *testing.T) {
	restoreSanction := pinSanction(t, nil)
	defer restoreSanction()
	restoreLoad := pinLoad(t, railsReading{load1: 14.0, load5: 9.0, psi: 10})
	defer restoreLoad()

	rep := &Report{}
	RunRailsSelfChecks(rep, railsCatalog(t))
	lg := rep.Rails[1]
	if lg.OK {
		t.Fatal("load row reports OK over the gate")
	}
	if !strings.Contains(lg.Detail, "14.00") || !strings.Contains(lg.Detail, "12") {
		t.Fatalf("load-gate fail does not name measured vs gate: %s", lg.Detail)
	}
}

// TestRailsSelfChecksLadderViolation: a synthetic catalog carrying an
// out-of-ladder tier fails the scope_ladder row NAMING the offending
// primitive (the report is the evidence, not a count).
func TestRailsSelfChecksLadderViolation(t *testing.T) {
	restoreSanction := pinSanction(t, nil)
	defer restoreSanction()
	restoreLoad := pinLoad(t, railsReading{load1: 0.5, load5: 0.4, psi: 1})
	defer restoreLoad()

	cat := railsCatalog(t)
	// synthesize the violation in memory (the loader refuses it on disk —
	// which is exactly why the arm must be fed a hand-built catalog)
	bad := *cat.Primitives["D-002"]
	bad.Tier = &catalog.Tier{Raw: "L9", Min: 9}
	cat.Primitives["D-002"] = &bad

	rep := &Report{}
	RunRailsSelfChecks(rep, cat)
	ladder := rep.Rails[2]
	if ladder.OK {
		t.Fatal("scope_ladder row reports OK with an L9 tier in the catalog")
	}
	if !strings.Contains(ladder.Detail, "D-002") {
		t.Fatalf("ladder violation does not name the primitive: %s", ladder.Detail)
	}
}

// TestRailsSelfChecksEmptyCatalogNoPanic: a hand-built Report with no
// catalog is a no-op (RunRailsSelfChecks refuses nothing, reports nothing).
func TestRailsSelfChecksEmptyCatalogNoPanic(t *testing.T) {
	rep := &Report{}
	RunRailsSelfChecks(rep, nil)
	if len(rep.Rails) != 0 {
		t.Fatalf("nil catalog produced rails rows: %+v", rep.Rails)
	}
}

// TestRailsSanctionFailHintsReadOnlyEtc: the MISCHIEF-DF-13 L1 placement
// hint — when the sanction refusal carries *sanction.Details with
// ReadOnlyDir (the default /etc marker probed on a host whose /etc is not
// writable), the sanction row's detail appends the route that works there:
// a reason-bearing marker at $HOME/mischief-sanction pointed at by
// MISCHIEF_SANCTION_FILE. The row still FAILs — the hint explains the
// refusal, it never admits.
//
// ch:trace row=MISCHIEF-DF-13 spec=docs/TEST-PLANE.md (L1 sanctioned-run recipe) test=TestRailsSanctionFailHintsReadOnlyEtc evidence=internal/doctor/doctor.go witness=none:no-sanctioned-host-run-possible-in-worktree
func TestRailsSanctionFailHintsReadOnlyEtc(t *testing.T) {
	restoreSanction := pinSanction(t, sanction.NewDetails(
		&rails.Refusal{Reason: rails.ReasonSanction, Verdict: rails.VerdictAborted,
			Detail: `host "bunker-ephemeral-01" is not sanctioned for mischief (SPEC-13)`},
		sanction.Inspect{MarkerPath: sanction.DefaultMarkerPath}, true))
	defer restoreSanction()
	restoreLoad := pinLoad(t, railsReading{load1: 0.5, load5: 0.4, psi: 1})
	defer restoreLoad()

	rep := &Report{}
	RunRailsSelfChecks(rep, railsCatalog(t))
	san := rep.Rails[0]
	if san.OK || san.Check != "sanction_marker" {
		t.Fatalf("sanction row must FAIL and come first: %+v", san)
	}
	for _, want := range []string{"not sanctioned", sanction.HomeMarkerSuggestion, sanction.EnvSanctionFile} {
		if !strings.Contains(san.Detail, want) {
			t.Fatalf("read-only-etc hint must name %q: %s", want, san.Detail)
		}
	}
	// render: the hint is visible in the doctor's text form
	if out := Render(rep); !bytes.Contains(out, []byte(sanction.HomeMarkerSuggestion)) {
		t.Fatalf("render drops the L1 placement hint:\n%s", out)
	}
}

// TestRailsSanctionFailPlainRefusalNoHint: a plain (unwrapped) refusal — a
// host whose /etc IS writable, or a seam stubbed with the bare refusal —
// gets NO placement hint; the detail is the refusal text verbatim.
//
// ch:trace row=MISCHIEF-DF-13 spec=docs/TEST-PLANE.md (L1 sanctioned-run recipe) test=TestRailsSanctionFailPlainRefusalNoHint evidence=internal/doctor/doctor.go witness=none:no-sanctioned-host-run-possible-in-worktree
func TestRailsSanctionFailPlainRefusalNoHint(t *testing.T) {
	restore := pinSanction(t, errSanctionRefusal)
	defer restore()
	restoreLoad := pinLoad(t, railsReading{load1: 0.5, load5: 0.4, psi: 1})
	defer restoreLoad()

	rep := &Report{}
	RunRailsSelfChecks(rep, railsCatalog(t))
	san := rep.Rails[0]
	if san.OK {
		t.Fatal("sanction row reports OK on an unsanctioned host")
	}
	if strings.Contains(san.Detail, sanction.HomeMarkerSuggestion) {
		t.Fatalf("plain refusal must not carry the placement hint: %s", san.Detail)
	}
}

// TestRailsSanctionFailNamesHomeMarkerResidue (SANCTION-001, positive
// arm): on an unsanctioned host whose $HOME carries a marker-shaped file,
// the sanction row's finding NAMES the file's exact path — the re-detect
// guard over the residue class the gate deliberately ignores (SPEC-13
// probes /etc or the MISCHIEF_SANCTION_FILE override only). The render
// carries the path too.
//
// ch:trace row=SANCTION-001 spec=docs/SPEC-PLAN.md (SPEC-13 marker contract) test=TestRailsSanctionFailNamesHomeMarkerResidue evidence=internal/doctor/rails_test.go witness=none:no-sanctioned-host-run-possible-in-worktree
func TestRailsSanctionFailNamesHomeMarkerResidue(t *testing.T) {
	restore := pinSanction(t, errSanctionRefusal)
	defer restore()
	restoreResidue := pinHomeResidue(t, "/home/agent/.mischief-sanction")
	defer restoreResidue()
	restoreLoad := pinLoad(t, railsReading{load1: 0.5, load5: 0.4, psi: 1})
	defer restoreLoad()

	rep := &Report{}
	RunRailsSelfChecks(rep, railsCatalog(t))
	san := rep.Rails[0]
	if san.OK || san.Check != "sanction_marker" {
		t.Fatalf("sanction row must FAIL and come first: %+v", san)
	}
	for _, want := range []string{"/home/agent/.mischief-sanction", "out-of-agent", "marker-shaped"} {
		if !strings.Contains(san.Detail, want) {
			t.Fatalf("residue finding must name %q: %s", want, san.Detail)
		}
	}
	if out := Render(rep); !bytes.Contains(out, []byte("/home/agent/.mischief-sanction")) {
		t.Fatalf("render drops the residue path:\n%s", out)
	}
}

// TestRailsSanctionFailNoResidueFindingOnCleanHome (SANCTION-001, negative
// arm): the SAME unsanctioned host with no marker-shaped file in $HOME
// carries NO residue finding — the guard reports only what it actually
// saw, never a generic nag.
//
// ch:trace row=SANCTION-001 spec=docs/SPEC-PLAN.md (SPEC-13 marker contract) test=TestRailsSanctionFailNoResidueFindingOnCleanHome evidence=internal/doctor/rails_test.go witness=none:no-sanctioned-host-run-possible-in-worktree
func TestRailsSanctionFailNoResidueFindingOnCleanHome(t *testing.T) {
	restore := pinSanction(t, errSanctionRefusal)
	defer restore()
	restoreResidue := pinHomeResidue(t)
	defer restoreResidue()
	restoreLoad := pinLoad(t, railsReading{load1: 0.5, load5: 0.4, psi: 1})
	defer restoreLoad()

	rep := &Report{}
	RunRailsSelfChecks(rep, railsCatalog(t))
	san := rep.Rails[0]
	if san.OK || san.Check != "sanction_marker" {
		t.Fatalf("sanction row must FAIL and come first: %+v", san)
	}
	for _, banned := range []string{"out-of-agent", "marker-shaped"} {
		if strings.Contains(san.Detail, banned) {
			t.Fatalf("clean home must carry no residue finding, got %q in: %s", banned, san.Detail)
		}
	}
}

// TestRailsSanctionedHostNoResidueFinding (SANCTION-001, admission
// unchanged): a SANCTIONED host's sanction row stays OK and names no
// residue even when the scan finds one — the guard rides the unsanctioned
// FAIL arm only and never touches admission.
//
// ch:trace row=SANCTION-001 spec=docs/SPEC-PLAN.md (SPEC-13 marker contract) test=TestRailsSanctionedHostNoResidueFinding evidence=internal/doctor/rails_test.go witness=none:no-sanctioned-host-run-possible-in-worktree
func TestRailsSanctionedHostNoResidueFinding(t *testing.T) {
	restore := pinSanction(t, nil)
	defer restore()
	restoreResidue := pinHomeResidue(t, "/home/agent/.mischief-sanction")
	defer restoreResidue()
	restoreLoad := pinLoad(t, railsReading{load1: 0.5, load5: 0.4, psi: 1})
	defer restoreLoad()

	rep := &Report{}
	RunRailsSelfChecks(rep, railsCatalog(t))
	san := rep.Rails[0]
	if !san.OK || san.Check != "sanction_marker" {
		t.Fatalf("sanctioned host's sanction row must be OK: %+v", san)
	}
	if strings.Contains(san.Detail, "marker-shaped") {
		t.Fatalf("sanctioned host must carry no residue finding: %s", san.Detail)
	}
}

// TestDoctorSeamComposesSanctionScan (SANCTION-001): the doctor's
// production seam resolves THROUGH sanction.HomeResidue's own seams —
// injecting a t.TempDir home via sanction Options makes the doctor's
// default seam report the exact path. This is the composition the CLI
// runs on the real host, exercised without touching the real HOME.
//
// ch:trace row=SANCTION-001 spec=docs/SPEC-PLAN.md (SPEC-13 marker contract) test=TestDoctorSeamComposesSanctionScan evidence=internal/doctor/rails_test.go witness=none:no-sanctioned-host-run-possible-in-worktree
func TestDoctorSeamComposesSanctionScan(t *testing.T) {
	home := t.TempDir()
	marker := filepath.Join(home, ".mischief-sanction")
	if err := os.WriteFile(marker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	restoreResidue := pinHomeResidue(t, sanction.HomeResidue(sanction.Options{
		HomeDir: func() (string, error) { return home, nil },
	})...)
	defer restoreResidue()
	got := HomeResidue()
	if len(got) != 1 || got[0] != marker {
		t.Fatalf("doctor seam resolved %v, want exactly [%s]", got, marker)
	}
}
