#!/usr/bin/env bash
# F7 section C: SigV4-signed HTTP range GETs against a real zeros3 binary after `authority optimize -apply`
# turned the fixtures into version-3 (residual) and version-2 (primed) delta bodies. Every range is compared
# with the fixture file itself. Loopback only, disposable store.
# Usage: ZBIN=<zeros3 binary> W=<scratch dir with fix/> [N=ranges per object] [PORT=19300] http_ranges.sh
set -euo pipefail
: "${ZBIN:?}" "${W:?}"
N=${N:-150}; PORT=${PORT:-19300}
AK=AKIAF7AUDITLOCAL0001; SK=F7AuditLocalSecretKeyForDisposableStore01; REG=us-east-1
U="http://127.0.0.1:$PORT"
s3() { local m=$1 u=$2; shift 2; curl -sS --fail-with-body -X "$m" --aws-sigv4 "aws:amz:$REG:s3" --user "$AK:$SK" "$@" "$u"; }
up() { "$ZBIN" serve -store "$W/store" -addr 127.0.0.1:$PORT -access-key $AK -secret-key $SK -region $REG >>"$W/serve.log" 2>&1 & echo $! >"$W/pid"
       for _ in $(seq 100); do curl -s -o /dev/null "$U/" && return 0; sleep 0.1; done; echo "no server" >&2; exit 1; }
down() { kill "$(cat "$W/pid")"; wait "$(cat "$W/pid")" 2>/dev/null || true; }
rm -rf "$W/store"; : >"$W/serve.log"
up
s3 PUT "$U/b" -o /dev/null
for f in "$W"/fix/*; do s3 PUT "$U/b/$(basename "$f")" -T "$f" -o /dev/null; done
down
echo "== optimize"; "$ZBIN" authority optimize -store "$W/store" -apply -archive -max-depth 2 -max-bases 2 2>&1 | tail -3
"$ZBIN" authority features -store "$W/store" 2>&1 | tail -2
grep -o '"xd[23]"' "$W/store/FORMAT.json" | tr '\n' ' '; echo
run() { # label, extra env for serve
  up
  python3 -I - "$W" "$U" "$N" "$AK" "$SK" "$REG" "$1" <<'PY'
import os, random, subprocess, sys, hashlib
W, U, N, AK, SK, REG, label = sys.argv[1], sys.argv[2], int(sys.argv[3]), *sys.argv[4:]
fix = os.path.join(W, "fix"); r = random.Random(7)
ok = bad = 0; bads = []
def get(key, rng):
    cmd = ["curl", "-sS", "--fail-with-body", "--aws-sigv4", f"aws:amz:{REG}:s3", "--user", f"{AK}:{SK}", "-o", "-"]
    if rng: cmd += ["-H", f"Range: bytes={rng}"]
    return subprocess.run(cmd + [f"{U}/b/{key}"], capture_output=True, check=False).stdout
for key in sorted(os.listdir(fix)):
    want = open(os.path.join(fix, key), "rb").read(); n = len(want)
    cases = [None, f"0-0", f"{n-1}-{n-1}", f"-{min(n, 1)}", f"-{min(n, 70000)}", f"{n-5}-"]
    for b in (16384, 65536, 1 << 20):  # window, frame-ish and 1 MiB boundaries
        for k in range(1, 4):
            if k*b < n: cases += [f"{k*b-1}-{k*b}", f"{k*b-3}-{k*b+2}", f"{k*b}-{min(n-1, k*b+b)}"]
    for _ in range(N):
        a = r.randrange(n); ln = r.choice([1, 7, 4096, 16384, 65537, 300000]); cases.append(f"{a}-{min(n-1, a+ln-1)}")
    for c in cases:
        got = get(key, c)
        if c is None: exp = want
        elif c.startswith("-"): exp = want[-int(c[1:]):]
        elif c.endswith("-"): exp = want[int(c[:-1]):]
        else:
            a, b = map(int, c.split("-")); exp = want[a:b+1]
        if got == exp: ok += 1
        else:
            bad += 1; bads.append((key, c, len(got), len(exp)))
print(f"{label}: ranges ok={ok} bad={bad}", ("bad: %s" % bads[:5]) if bads else "")
PY
  down
}
run "served(default chunk cache)"
ZEROS3_CHUNK_CACHE_MIB=0 run "served(chunk cache off)"
echo "== verify"; "$ZBIN" verify -store "$W/store" 2>&1 | tail -2 || true
