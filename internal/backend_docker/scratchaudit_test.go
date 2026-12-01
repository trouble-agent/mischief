package backend_docker

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// scratchAudit is the leak audit's testable core (MISCHIEF-DF-082): it is a
// pure decision function over container NAMES, so both the recycled-pid
// adoption path and the genuine-leak path can be pinned without depending on
// the host's real pid table or clock.
//
// Failure path it closes: a dead interrupted run's scratch container carries
// <prefix><itspid>-<mint>. If the OS later recycles that pid number into the
// CURRENT test process, the old pid-only check both (a) skipped it in the
// sweep (pid match treated it as ours) and (b) adopted it as this run's leak
// (pid match, not running, mint older than the grace window) — a false red.
//
// This-run adoption now additionally requires proof the pid was NOT recycled:
// the process holding the name's embedded PID must have started no later than
// the container's mint stamp (its /proc/<pid>/stat field 22 start time). A
// mint that predates the current holder's start can only belong to a dead
// predecessor, so the leftover is swept, never flagged.
type scratchAudit struct {
	names     []string            // all mischief-l0-* names (docker ps -a)
	active    map[string]bool     // names that are currently RUNNING
	current   int                 // os.Getpid() of this run
	now       time.Time           // audit instant (injectable)
	grace     time.Duration       // mint grace for in-flight containers
	alive     func(int) bool      // /proc/<pid> exists
	procStart func(int) (time.Time, bool) // /proc/<pid>/stat field 22 -> wall clock
}

// defaultScratchAudit wires the real host surfaces.
func defaultScratchAudit(names []string, active map[string]bool) scratchAudit {
	return scratchAudit{
		names:     names,
		active:    active,
		current:   os.Getpid(),
		now:       time.Now(),
		grace:     5 * time.Minute,
		alive:     pidAlive,
		procStart: procStartTime,
	}
}

// ours reports whether the name provably belongs to THIS run: embedded pid is
// ours AND the process holding that pid started no later than the mint stamp.
// A recycled pid (mint predates the current holder's start) is NOT ours, and
// an unparsable mint carries no proof of ownership either way.
func (a scratchAudit) ours(name string) bool {
	if !strings.HasPrefix(name, ScratchNamePrefix) {
		return false
	}
	if scratchNamePID(name) != a.current {
		return false
	}
	mint := scratchNameMintTime(name)
	if mint.IsZero() {
		return false
	}
	start, ok := a.procStart(a.current)
	if !ok {
		return false
	}
	return !mint.Before(start)
}

// stale lists leftovers this run may remove:
//   - a holder pid that is dead;
//   - a holder pid that is alive but started AFTER the container's mint (the
//     pid was recycled to an unrelated process);
//   - our own pid with a mint that predates this process's start (the pid was
//     recycled INTO us — the false-adoption case).
//
// A container held by a live process that started before its mint is a
// genuine unrelated holder and is left alone.
func (a scratchAudit) stale() []string {
	ownStart, ownOK := a.procStart(a.current)
	var out []string
	for _, n := range a.names {
		if !strings.HasPrefix(n, ScratchNamePrefix) {
			continue
		}
		pid := scratchNamePID(n)
		if pid == 0 {
			continue
		}
		mint := scratchNameMintTime(n)
		if pid == a.current {
			if ownOK && !mint.IsZero() && mint.Before(ownStart) {
				out = append(out, n)
			}
			continue
		}
		if !a.alive(pid) {
			out = append(out, n)
			continue
		}
		holderStart, ok := a.procStart(pid)
		if !ok || mint.IsZero() {
			continue
		}
		if holderStart.After(mint) {
			out = append(out, n)
		}
	}
	return out
}

// leaked lists THIS run's leftovers that survived cleanup: provably ours, not
// running, and minted longer ago than the grace window (recent mints may be
// in the middle of their own cleanup).
func (a scratchAudit) leaked() []string {
	var out []string
	for _, n := range a.names {
		if !a.ours(n) || a.active[n] {
			continue
		}
		if mint := scratchNameMintTime(n); a.now.Sub(mint) < a.grace {
			continue
		}
		out = append(out, n)
	}
	return out
}

var (
	clkTckOnce sync.Once
	clkTck     = 100.0 // Linux default; corrected below when getconf answers
)

// sysClkTck is USER_HZ (/proc/<pid>/stat field 22's unit).
func sysClkTck() float64 {
	clkTckOnce.Do(func() {
		out, err := exec.Command("getconf", "CLK_TCK").Output()
		if err != nil {
			return
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
		if err == nil && v > 0 {
			clkTck = v
		}
	})
	return clkTck
}

// procBootTime reads the kernel boot wall-clock (/proc/stat btime line).
func procBootTime() (time.Time, bool) {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return time.Time{}, false
	}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "btime ") {
			continue
		}
		sec, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, "btime ")), 10, 64)
		if err != nil {
			return time.Time{}, false
		}
		return time.Unix(sec, 0), true
	}
	return time.Time{}, false
}

// procStartTime converts /proc/<pid>/stat field 22 (start time in jiffies
// since boot) into a wall-clock instant. The comm field (2) may contain
// spaces and parens, so the field walk starts after the LAST ')'.
func procStartTime(pid int) (time.Time, bool) {
	if pid <= 0 {
		return time.Time{}, false
	}
	raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return time.Time{}, false
	}
	s := string(raw)
	end := strings.LastIndex(s, ")")
	if end < 0 || end+2 > len(s) {
		return time.Time{}, false
	}
	fields := strings.Fields(s[end+2:]) // field 3 (state) is index 0
	if len(fields) < 20 {
		return time.Time{}, false
	}
	jiff, err := strconv.ParseInt(fields[19], 10, 64) // field 22
	if err != nil {
		return time.Time{}, false
	}
	boot, ok := procBootTime()
	if !ok {
		return time.Time{}, false
	}
	return boot.Add(time.Duration(float64(jiff) / sysClkTck() * float64(time.Second))), true
}

// TestScratchAuditCore is the pure arm of MISCHIEF-DF-082: a recycled pid can
// never adopt a stale leftover (AC-1), and a genuine this-run leak is still
// reported (AC-3) without docker.
func TestScratchAuditCore(t *testing.T) {
	now := time.Now()
	ownStart := now.Add(-90 * time.Minute) // this process "started" 90m ago
	const mine = 4242
	const grace = 5 * time.Minute

	deadPID := 7777
	recycledPID := 8888 // alive, but its current holder started AFTER the mint
	heldPID := 9999     // alive and held since before the mint

	alive := func(pid int) bool { return pid != deadPID }
	start := func(pid int) (time.Time, bool) {
		switch pid {
		case mine:
			return ownStart, true
		case recycledPID:
			return now.Add(-1 * time.Minute), true // started after a 1h-old mint
		case heldPID:
			return now.Add(-3 * time.Hour), true // held since before a 1h-old mint
		}
		return time.Time{}, false
	}
	name := func(pid int, mint time.Time) string {
		return ScratchNamePrefix + strconv.Itoa(pid) + "-" + strconv.FormatInt(mint.UnixNano(), 10)
	}
	audit := func(names ...string) scratchAudit {
		return scratchAudit{names: names, active: map[string]bool{}, current: mine,
			now: now, grace: grace, alive: alive, procStart: start}
	}

	cases := []struct {
		desc     string
		name     string
		wantStale bool
		wantLeak bool
	}{
		{"stale leftover recycled into our pid (mint predates our start)", name(mine, now.Add(-2*time.Hour)), true, false},
		{"genuine this-run leak (minted after our start, past grace)", name(mine, now.Add(-6*time.Minute)), false, true},
		{"recent mint inside the grace window is not a leak yet", name(mine, now.Add(-1*time.Minute)), false, false},
		{"dead holder is stale", name(deadPID, now.Add(-time.Hour)), true, false},
		{"live holder that started after the mint is recycled and stale", name(recycledPID, now.Add(-time.Hour)), true, false},
		{"live holder held since before the mint is left alone", name(heldPID, now.Add(-time.Hour)), false, false},
	}
	for _, tc := range cases {
		a := audit(tc.name)
		gotStale := contains(a.stale(), tc.name)
		gotLeak := contains(a.leaked(), tc.name)
		if gotStale != tc.wantStale || gotLeak != tc.wantLeak {
			t.Errorf("%s: stale=%t leak=%t want stale=%t leak=%t", tc.desc, gotStale, gotLeak, tc.wantStale, tc.wantLeak)
		}
	}
	// The AC-1 invariant, stated directly: a container that is stale is never
	// simultaneously reported as this run's leak.
	for _, tc := range cases {
		a := audit(tc.name)
		if contains(a.stale(), tc.name) && contains(a.leaked(), tc.name) {
			t.Errorf("invariant violated: %q classified both stale and leaked", tc.name)
		}
	}
	// A malformed mint carries no ownership proof: not adopted, not flagged.
	if a := audit(ScratchNamePrefix + strconv.Itoa(mine) + "-not-a-number"); contains(a.leaked(), a.names[0]) {
		t.Fatalf("malformed mint must not be adopted as this run's leak")
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
