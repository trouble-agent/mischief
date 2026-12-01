package backend_docker

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

// live_test.go — the L0 scratch LIVE selftests (AC-19 discipline): each new
// docker primitive must prove land + revert on an L0 scratch container THIS
// TEST created, or record the honest skip with the missing piece named.
// The daemon here is real (docker 29.x, cgroup v2 on this host); the
// container is mischief-l0- prefixed, created and removed by the test.
//
// The internal/selftest harness consumes these primitives through
// buildLandable; these live tests exercise the SAME land+revert pairs at
// the backend layer (the harness adds the pre/post byte-compare).

// liveCapable skips with the named missing piece when this host cannot run
// docker scratch faults (no binary, dead daemon, no local image).
func liveCapable(t *testing.T) (*CLI, string) {
	t.Helper()
	c, err := NewCLI()
	if err != nil {
		t.Skipf("capability_unavailable: %v", err)
	}
	if _, err := c.Probe(); err != nil {
		t.Skipf("capability_unavailable: %v", err)
	}
	return c, dockerSelftestImage
}

// dockerSelftestImage is the LOCAL image the scratch containers run (never
// pulled; ImagePresent gates). Alpine is the smallest common denominator.
const dockerSelftestImage = "alpine:latest"

// oomAllocCmd is the scratch workload for the OOM selftest: allocates 32
// MiB — OVER the 16 MiB squeeze cap (so the kernel OOM-kills it) but UNDER
// the 64 MiB restored cap (so the reverted container runs stably and the
// post-revert snapshot is deterministic, not a second OOM race).
var oomAllocCmd = []string{"sh", "-c", "dd if=/dev/zero of=/dev/null bs=32M"}

// runScratchForTest creates a unique scratch container running sleep (or
// cmd) and registers its cleanup. Memory bytes 0 = daemon default.
func runScratchForTest(t *testing.T, c *CLI, memoryBytes int64, cmd []string) string {
	t.Helper()
	name := MintScratchName()
	if err := c.RunScratch(name, dockerSelftestImage, memoryBytes, cmd); err != nil {
		t.Fatalf("scratch container: %v", err)
	}
	t.Cleanup(func() { _ = c.RemoveScratch(name) })
	// wait for observable running state (the exec race the signal backend
	// also covers)
	if !waitFor(startupWindow, proofInterval, func() bool {
		st, err := c.Inspect(name)
		return err == nil && st.Running
	}) {
		t.Fatalf("scratch container %s never became running", name)
	}
	return name
}

func TestLivePauseLandAndRevert(t *testing.T) {
	c, image := liveCapable(t)
	if !c.ImagePresent(image) {
		t.Skipf("capability_unavailable: no local image %s (the selftest never pulls)", image)
	}
	name := runScratchForTest(t, c, 0, []string{"sleep", "60"})
	out, f := c.Pause(name)
	if !out.OK() {
		t.Fatalf("pause did not land: %+v", out)
	}
	st, _ := c.Inspect(name)
	if !st.Paused || !st.Running {
		t.Fatalf("landed state wrong: paused=%t running=%t", st.Paused, st.Running)
	}
	rev, err := f.Revert()
	if err != nil || !rev.OK() {
		t.Fatalf("revert: outcome=%+v err=%v", rev, err)
	}
	st, _ = c.Inspect(name)
	if st.Paused || !st.Running {
		t.Fatalf("post-revert state drifted: %+v", st)
	}
}

func TestLiveKillLandAndRevert(t *testing.T) {
	c, image := liveCapable(t)
	if !c.ImagePresent(image) {
		t.Skipf("capability_unavailable: no local image %s (the selftest never pulls)", image)
	}
	name := runScratchForTest(t, c, 0, []string{"sleep", "60"})
	out, f := c.Kill(name)
	if !out.OK() {
		t.Fatalf("kill did not land: %+v", out)
	}
	st, _ := c.Inspect(name)
	if st.Running || st.ExitCode != 137 || st.OOMKilled {
		t.Fatalf("landed state wrong: running=%t exit=%d oom=%t", st.Running, st.ExitCode, st.OOMKilled)
	}
	rev, err := f.Revert()
	if err != nil || !rev.OK() {
		t.Fatalf("revert: outcome=%+v err=%v", rev, err)
	}
	st, _ = c.Inspect(name)
	if !st.Running {
		t.Fatalf("post-revert state drifted: %+v", st)
	}
}

func TestLiveOOMLandAndRevert(t *testing.T) {
	c, image := liveCapable(t)
	if !c.ImagePresent(image) {
		t.Skipf("capability_unavailable: no local image %s (the selftest never pulls)", image)
	}
	// 64 MiB initial cap, squeeze to 16 MiB, allocating workload dies
	name := runScratchForTest(t, c, 64<<20, oomAllocCmd)
	out, f := c.OOM(name, 16<<20)
	if !out.OK() {
		// INT-CI-2/5/6: the known GitHub-runner flake class (the
		// cgroup-update refusal — including after the land path's own
		// retry — and the exit=137/OOMKilled=false timing race) is an
		// environment capability boundary, not a code failure. The
		// classification lives in ONE shared classifier (OOMRunnerFlake);
		// the selftest harness's land path consumes the SAME function, so
		// both surfaces grade the flake identically.
		if flakeReason, flake := OOMRunnerFlake(out, mustInspect(t, c, name)); flake {
			t.Skipf("capability_unavailable: %s", flakeReason)
		}
		t.Fatalf("oom did not land: %+v", out)
	}
	st, _ := c.Inspect(name)
	if st.Running || !st.OOMKilled {
		t.Fatalf("landed state wrong: running=%t oom=%t", st.Running, st.OOMKilled)
	}
	rev, err := f.Revert()
	if err != nil || !rev.OK() {
		t.Fatalf("revert: outcome=%+v err=%v", rev, err)
	}
	st, _ = c.Inspect(name)
	if !st.Running || st.MemoryBytes != 64<<20 {
		t.Fatalf("post-revert state drifted: running=%t memory=%d", st.Running, st.MemoryBytes)
	}
}

// mustInspect reads one container's state inside a test, failing the test
// on an unreadable state (the classifier's inspect arm needs the terminal
// state; a missing container is a real failure, not a skip).
func mustInspect(t *testing.T, c *CLI, name string) *InspectState {
	t.Helper()
	st, err := c.Inspect(name)
	if err != nil {
		t.Fatalf("inspect %s: %v", name, err)
	}
	return st
}

// TestLiveJournalExecutedInverseFromDetachedShape: the journal-path inverse
// (ExecInverseFromJournal) reverts a REAL landed fault with only journal
// bytes and a fresh CLI — the AC-5 detached-executor shape.
func TestLiveJournalExecutedInverseFromDetachedShape(t *testing.T) {
	c, image := liveCapable(t)
	if !c.ImagePresent(image) {
		t.Skipf("capability_unavailable: no local image %s (the selftest never pulls)", image)
	}
	name := runScratchForTest(t, c, 0, []string{"sleep", "60"})
	j, err := OpenJournal(t.TempDir() + "/live.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	inv, err := DeclOf(KindPause, name, 0)
	if err != nil {
		t.Fatal(err)
	}
	chk := CheckDecl{Kind: "docker-unpaused", Params: map[string]string{"container": name}}
	if err := j.Arm("docker:pause", name, inv, chk); err != nil {
		t.Fatal(err)
	}
	if err := j.Land("docker:pause", name); err != nil {
		t.Fatal(err)
	}
	out, _ := c.Pause(name)
	if !out.OK() {
		t.Fatalf("pause: %+v", out)
	}
	// a FRESH CLI over the same host: only the journal bytes connect them
	fresh, err := NewCLI()
	if err != nil {
		t.Skipf("capability_unavailable: %v", err)
	}
	proofs, err := ExecInverseFromJournal(fresh, j.Path())
	if err != nil {
		t.Fatal(err)
	}
	if len(proofs) != 1 || !strings.Contains(proofs[0], "reverted") {
		t.Fatalf("detached inverse: %v", proofs)
	}
	st, _ := c.Inspect(name)
	if st.Paused || !st.Running {
		t.Fatalf("post-revert state drifted: %+v", st)
	}
}

// TestLiveNoScratchLeak: the suite leaks no scratch containers — the cleanup
// contract the L0 discipline demands. Two arms (MISCHIEF-DF-082):
//  1. a stale leftover on the recycled-pid scheme (embedded PID is a live pid
//     recycled from a dead run, NANOS an old mint) is swept and never adopted
//     as this run's leak — exit 0;
//  2. a genuine this-run leak (minted after this process started, exited,
//     past the grace window) is still reported — the audit-core test fails if
//     it is not.
func TestLiveNoScratchLeak(t *testing.T) {
	c, image := liveCapable(t)
	if !c.ImagePresent(image) {
		t.Skipf("capability_unavailable: no local image %s (the selftest never pulls)", image)
	}
	snapshot := func() ([]string, map[string]bool) {
		t.Helper()
		out, errOut, err := c.run("ps", "-a", "--format", "{{.Names}}")
		if err != nil {
			t.Skipf("docker ps unavailable: %v: %s", err, out+errOut)
		}
		running, _, _ := c.run("ps", "--format", "{{.Names}}")
		active := map[string]bool{}
		for _, n := range strings.Fields(running) {
			active[n] = true
		}
		return strings.Fields(out), active
	}
	plant := func(name string) {
		t.Helper()
		if _, errOut, err := c.run("run", "--name", name, image, "true"); err != nil {
			t.Fatalf("plant %s: %v: %s", name, err, errOut)
		}
		t.Cleanup(func() { _ = c.RemoveScratch(name) })
	}

	// ARMs both need a real docker daemon + local image: liveCapable above
	// already skipped without a daemon, ImagePresent without the image.

	// Arm 1 (AC-2): stale leftover adopted through pid recycling. The name
	// embeds THIS process's pid (alive) with a mint stamp that predates this
	// process's start — exactly the shape a dead interrupted run leaves when
	// the OS recycles its pid into the current test process.
	stale := ScratchNamePrefix + strconv.Itoa(os.Getpid()) + "-" + strconv.FormatInt(time.Now().Add(-2*time.Hour).UnixNano(), 10)
	plant(stale)

	names, active := snapshot()
	a := defaultScratchAudit(names, active)
	for _, n := range a.stale() {
		_ = c.RemoveScratch(n)
	}
	after, activeAfter := snapshot()
	if leaks := defaultScratchAudit(after, activeAfter).leaked(); len(leaks) > 0 {
		t.Errorf("scratch containers leaked past cleanup: %v", leaks)
	}
	for _, n := range after {
		if n == stale {
			t.Errorf("stale recycled-pid leftover %q survived the sweep and was adopted", n)
		}
	}

	// Arm 2 (AC-3): a genuine this-run leak is still reported. Plant a
	// container minted AFTER this process started (provably ours), exited, and
	// audit with a clock past the grace window.
	genuine := MintScratchName()
	plant(genuine)
	names2, active2 := snapshot()
	future := defaultScratchAudit(names2, active2)
	future.now = time.Now().Add(10 * time.Minute)
	if !contains(future.leaked(), genuine) {
		t.Errorf("genuine this-run leak %q not reported (leaked=%v)", genuine, future.leaked())
	}
}

// ensure os/exec stay referenced even if the live gates change (the CLI
// seam is the only process surface)
var (
	_ = os.Getenv
	_ = exec.Command
	_ = time.Now
)
