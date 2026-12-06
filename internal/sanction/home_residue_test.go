// Out-of-agent marker residue (SANCTION-001): HomeResidue's scan over
// $HOME — the re-detect guard for marker-shaped files the admission gate
// deliberately ignores. BOTH arms run on injected seams: a t.TempDir home
// carries the fixture and the positive arm asserts the EXACT path, while
// the clean-home / unresolvable-home / failing-probe arms assert no
// finding. No test touches this process's real HOME (the HomeDir/StatFile
// seams exist precisely so they never have to).
//
// ch:trace row=SANCTION-001 spec=docs/SPEC-PLAN.md (SPEC-13 marker contract) test=internal/sanction/home_residue_test.go evidence=internal/sanction/home_residue_test.go witness=none:no-sanctioned-host-run-possible-in-worktree
package sanction

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// homeOpts builds Options whose HomeDir points the scan at the given temp
// home and everything else is inert (the scan reads no marker, env or
// hostname — it is a pure filesystem-presence probe).
func homeOpts(home string) Options {
	return Options{
		HomeDir:   func() (string, error) { return home, nil },
		EnvLookup: func(string) (string, bool) { return "", false },
		Hostname:  func() (string, error) { return host, nil },
	}
}

// TestHomeResidueFindsDotfileMarker: the positive arm — a 0-byte
// .mischief-sanction in the injected home is reported with its EXACT
// absolute path (content is irrelevant to the shape: an empty file is
// exactly the residue class SANCTION-001 removed from this host).
//
// ch:trace row=SANCTION-001 spec=docs/SPEC-PLAN.md (SPEC-13 marker contract) test=TestHomeResidueFindsDotfileMarker evidence=internal/sanction/home_residue_test.go witness=none:no-sanctioned-host-run-possible-in-worktree
func TestHomeResidueFindsDotfileMarker(t *testing.T) {
	home := t.TempDir()
	marker := filepath.Join(home, ".mischief-sanction")
	if err := os.WriteFile(marker, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	got := HomeResidue(homeOpts(home))
	if len(got) != 1 || got[0] != marker {
		t.Fatalf("HomeResidue()=%v, want exactly [%s]", got, marker)
	}
}

// TestHomeResidueFindsPlainMarker: the recipe-shaped name (no dot prefix)
// is marker-shaped too and is reported the same way — the file may even
// carry a reason line, which changes nothing: at $HOME it sanctions
// nothing either way.
//
// ch:trace row=SANCTION-001 spec=docs/SPEC-PLAN.md (SPEC-13 marker contract) test=TestHomeResidueFindsPlainMarker evidence=internal/sanction/home_residue_test.go witness=none:no-sanctioned-host-run-possible-in-worktree
func TestHomeResidueFindsPlainMarker(t *testing.T) {
	home := t.TempDir()
	marker := filepath.Join(home, "mischief-sanction")
	if err := os.WriteFile(marker, []byte("# looks official\nstill not a sanction input\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := HomeResidue(homeOpts(home))
	if len(got) != 1 || got[0] != marker {
		t.Fatalf("HomeResidue()=%v, want exactly [%s]", got, marker)
	}
}

// TestHomeResidueBothNamesDeterministicOrder: both names present — both
// paths reported, in HomeMarkerNames' fixed order (the finding text must
// be deterministic for the doctor's render).
//
// ch:trace row=SANCTION-001 spec=docs/SPEC-PLAN.md (SPEC-13 marker contract) test=TestHomeResidueBothNamesDeterministicOrder evidence=internal/sanction/home_residue_test.go witness=none:no-sanctioned-host-run-possible-in-worktree
func TestHomeResidueBothNamesDeterministicOrder(t *testing.T) {
	home := t.TempDir()
	for _, name := range HomeMarkerNames {
		if err := os.WriteFile(filepath.Join(home, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := HomeResidue(homeOpts(home))
	want := []string{
		filepath.Join(home, HomeMarkerNames[0]),
		filepath.Join(home, HomeMarkerNames[1]),
	}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("HomeResidue()=%v, want %v in fixed order", got, want)
	}
}

// TestHomeResidueNegativeControl: the NEGATIVE arm — with no marker-shaped
// file in the injected home the scan reports NOTHING. Near-miss names
// (bak suffix, missing hyphen, unrelated dotfiles) are not marker-shaped
// and must not be reported: the guard names only what it actually saw.
//
// ch:trace row=SANCTION-001 spec=docs/SPEC-PLAN.md (SPEC-13 marker contract) test=TestHomeResidueNegativeControl evidence=internal/sanction/home_residue_test.go witness=none:no-sanctioned-host-run-possible-in-worktree
func TestHomeResidueNegativeControl(t *testing.T) {
	cases := []struct {
		name  string
		files []string
	}{
		{"empty home", nil},
		{"unrelated dotfiles only", []string{".profile", ".bashrc"}},
		{"near-miss names only", []string{"mischief-sanction.bak", "mischiefsanction", "mischief-sanctions", ".mischief-sanction-old"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			for _, f := range tc.files {
				if err := os.WriteFile(filepath.Join(home, f), nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if got := HomeResidue(homeOpts(home)); got != nil {
				t.Fatalf("clean home reported residue %v; want none", got)
			}
		})
	}
}

// TestHomeResidueUnresolvableHomeAndFailingProbe: the scan never errors —
// a home that cannot be resolved, an empty resolution, or a failing
// existence probe all report nothing (diagnostic evidence must not fail an
// admission that does not depend on it, and there is no finding to name
// when the scan cannot see).
//
// ch:trace row=SANCTION-001 spec=docs/SPEC-PLAN.md (SPEC-13 marker contract) test=TestHomeResidueUnresolvableHomeAndFailingProbe evidence=internal/sanction/home_residue_test.go witness=none:no-sanctioned-host-run-possible-in-worktree
func TestHomeResidueUnresolvableHomeAndFailingProbe(t *testing.T) {
	failing := Options{HomeDir: func() (string, error) { return "", errors.New("no home") }}
	if got := HomeResidue(failing); got != nil {
		t.Fatalf("unresolvable home reported %v; want none", got)
	}
	empty := Options{HomeDir: func() (string, error) { return "", nil }}
	if got := HomeResidue(empty); got != nil {
		t.Fatalf("empty home resolution reported %v; want none", got)
	}
	blind := Options{
		HomeDir:  func() (string, error) { return t.TempDir(), nil },
		StatFile: func(string) error { return errors.New("probe failed") },
	}
	if got := HomeResidue(blind); got != nil {
		t.Fatalf("failing probe reported %v; want none", got)
	}
}

// TestScanWritesNothing: the read-only property extends to the residue
// scan — one existence probe per marker name, no content read, no write.
// A recording StatFile pins the exact probe set; the production StatFile
// (os.Stat) is used so the probe is the real one.
//
// ch:trace row=SANCTION-001 spec=docs/SPEC-PLAN.md (SPEC-13 marker contract) test=TestScanWritesNothing evidence=internal/sanction/home_residue_test.go witness=none:no-sanctioned-host-run-possible-in-worktree
func TestScanWritesNothing(t *testing.T) {
	home := t.TempDir()
	var probed []string
	opts := homeOpts(home)
	opts.StatFile = func(path string) error {
		probed = append(probed, path)
		_, err := os.Stat(path)
		return err
	}
	if got := HomeResidue(opts); got != nil {
		t.Fatalf("clean home reported %v; want none", got)
	}
	if len(probed) != len(HomeMarkerNames) {
		t.Fatalf("probed %d paths, want exactly %d (one per marker name)", len(probed), len(HomeMarkerNames))
	}
	for i, p := range probed {
		if want := filepath.Join(home, HomeMarkerNames[i]); p != want {
			t.Fatalf("probe %d touched %q, want %q", i, p, want)
		}
	}
}

// TestHomeResidueLeavesAdmissionUntouched: the residue scan is diagnostic
// only — an unsanctioned host stays unsanctioned and a sanctioned one
// stays admitted whether or not $HOME carries marker-shaped residue (the
// gate's input set does not grow: Check's admission arms are unchanged).
//
// ch:trace row=SANCTION-001 spec=docs/SPEC-PLAN.md (SPEC-13 marker contract) test=TestHomeResidueLeavesAdmissionUntouched evidence=internal/sanction/home_residue_test.go witness=none:no-sanctioned-host-run-possible-in-worktree
func TestHomeResidueLeavesAdmissionUntouched(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".mischief-sanction"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	scOpts := homeOpts(home)
	scOpts.MarkerRead = func(string) (string, error) { return "", os.ErrNotExist }
	err := Check(scOpts)
	if err == nil {
		t.Fatal("residue alone admitted the host; the gate must stay blind to $HOME markers")
	}
	if !strings.Contains(err.Error(), "not sanctioned") {
		t.Fatal("residue changed the refusal shape; admission must be unchanged")
	}
}
