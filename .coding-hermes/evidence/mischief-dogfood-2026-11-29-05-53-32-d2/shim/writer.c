/* mischief profile scenario writer — GENERATED per run, never committed.
 *
 * Writes PAYLOAD to argv[1] the way a correct write path must: advance by the
 * count write(2) returned and continue until the whole buffer is on the file.
 * Prints attempts=/shorts=/wrote=/payload= so the executor measures what the
 * injected fault actually did instead of trusting the shim.
 */
#include <errno.h>
#include <fcntl.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

static const char payload[] = "2f11dc445c0cc811b029ad27204c2f90";

int main(int argc, char **argv) {
  if (argc < 2) { fprintf(stderr, "usage: writer <path>\n"); return 2; }
  const size_t total = sizeof(payload) - 1;
  int fd = open(argv[1], O_WRONLY | O_CREAT | O_TRUNC, 0600);
  if (fd < 0) { fprintf(stderr, "open %s: %s\n", argv[1], strerror(errno)); return 3; }
  size_t off = 0;
  int attempts = 0, shorts = 0;
  while (off < total) {
    size_t want = total - off;
    ssize_t n = write(fd, payload + off, want);
    attempts++;
    if (n < 0) { fprintf(stderr, "write: %s\n", strerror(errno)); close(fd); return 4; }
    if (n == 0) { fprintf(stderr, "write returned 0\n"); close(fd); return 5; }
    if ((size_t)n < want) { shorts++; fprintf(stderr, "short write: asked %zu got %zd\n", want, n); }
    off += (size_t)n;
  }
  if (close(fd) != 0) { fprintf(stderr, "close: %s\n", strerror(errno)); return 6; }
  printf("attempts=%d shorts=%d wrote=%zu payload=%zu\n", attempts, shorts, off, total);
  return 0;
}
