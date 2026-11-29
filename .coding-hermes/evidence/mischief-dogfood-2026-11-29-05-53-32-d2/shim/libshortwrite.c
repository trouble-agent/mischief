/* mischief S-004 short-write shim — GENERATED per run, never committed.
 *
 * write(2) for ONE exact target path returns FEWER bytes than requested with
 * NO error — the POSIX-legal short write that a trusting caller mistakes for
 * a complete one. There is no -1 to check: only the return count tells the
 * truth, which is exactly the bug class S-004 exists to inject.
 *
 * Env: MCSHORT_PATH     exact target path to shorten
 *      MCSHORT_PROOF    injector counter path (never matched by the rule)
 *      MCSHORT_BUDGET   matching writes to shorten; <= 0 means all of them
 *      MCSHORT_FRACTION num/den of the requested bytes to land
 */
#define _GNU_SOURCE
#include <dlfcn.h>
#include <errno.h>
#include <fcntl.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

static ssize_t (*real_write)(int, const void *, size_t);
static char mshort_target[4096];
static char mshort_proof[4096];
static int mshort_budget = 1;
static int mshort_hits = 0;
static size_t mshort_num = 1;
static size_t mshort_den = 2;
static int mshort_ready = 0;

static void mshort_landproof(void) {
  if (mshort_proof[0] == '\0' || real_write == NULL) return;
  int f = open(mshort_proof, O_WRONLY | O_CREAT | O_TRUNC, 0600);
  if (f < 0) return;
  char line[4300];
  int n = snprintf(line, sizeof line, "hits=%d rule=write-short:%s:%zu/%zu\n",
                   mshort_hits, mshort_target, mshort_num, mshort_den);
  if (n > 0) (void)real_write(f, line, (size_t)n);
  close(f);
}

static int mshort_fd_matches(int fd) {
  char link[64];
  char path[4096];
  snprintf(link, sizeof link, "/proc/self/fd/%d", fd);
  ssize_t n = readlink(link, path, sizeof path - 1);
  if (n <= 0) return 0;
  path[n] = '\0';
  if (mshort_proof[0] != '\0' && strcmp(path, mshort_proof) == 0) return 0;
  return strcmp(path, mshort_target) == 0;
}

ssize_t write(int fd, const void *buf, size_t n) {
  if (real_write == NULL) {
    real_write = (ssize_t (*)(int, const void *, size_t))dlsym(RTLD_NEXT, "write");
  }
  if (real_write == NULL) { errno = ENOSYS; return -1; }
  if (mshort_ready && n > 1 && (mshort_budget <= 0 || mshort_hits < mshort_budget) && mshort_fd_matches(fd)) {
    mshort_hits++;
    mshort_landproof();
    size_t part = n * mshort_num / mshort_den;
    if (part == 0) part = 1;
    if (part >= n) part = n - 1;
    ssize_t w = real_write(fd, buf, part);
    if (w > 0) return w; /* THE SHORT WRITE: fewer bytes, no error */
  }
  return real_write(fd, buf, n);
}

__attribute__((constructor)) static void mshort_init(void) {
  const char *p = getenv("MCSHORT_PATH");
  if (p == NULL || p[0] == '\0') return;
  snprintf(mshort_target, sizeof mshort_target, "%s", p);
  const char *pr = getenv("MCSHORT_PROOF");
  if (pr != NULL) snprintf(mshort_proof, sizeof mshort_proof, "%s", pr);
  const char *b = getenv("MCSHORT_BUDGET");
  if (b != NULL) mshort_budget = atoi(b);
  const char *fr = getenv("MCSHORT_FRACTION");
  if (fr != NULL) {
    unsigned long a = 1, d = 2;
    if (sscanf(fr, "%lu/%lu", &a, &d) == 2 && d > 0 && a > 0 && a < d) {
      mshort_num = (size_t)a;
      mshort_den = (size_t)d;
    }
  }
  mshort_ready = 1;
}
