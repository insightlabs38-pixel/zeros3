#!/bin/bash
# Run from repository root. Isolate each disposable loopback store. No system-wide sync.
set -euo pipefail
dir=$(mktemp -d "${TMPDIR:?}/writes.XXXXXX")
pin=f668c49236441474132e17cf0bc7d65d3a42db9d
git show "$pin:zeros3.go" > "$dir/zeros3.go"
git show "$pin:testing-harnesses/deep-frontier/DF130/code/wbench/main.go" |
sed -e '/exec.Command("sync").Run()/d' \
    -e 's/"p99": r1(pct(lat, .99))/"wall_s": el, "cpu_s": v.cpu-u.cpu, "write_bytes": v.wr-u.wr, "syscw": v.wsys-u.wsys, "nreq": n, "p95": r1(pct(lat, .95)), "p99": r1(pct(lat, .99))/' > "$dir/wbench.go"
go build -o "$dir/wbench" "$dir/wbench.go"
go build -o "$dir/zeros3" "$dir/zeros3.go"
git hash-object "$dir/zeros3.go" >&2
if ss -H -ltn 'sport = :19931' | grep -q .; then echo 'Loopback lab port busy' >&2; exit 1; fi
run() {
  "$dir/wbench" -work "$dir" -arms "a=$dir/zeros3,aa=$dir/zeros3" -rounds 1 "$@"
}
run -mb 2 -cells 4K:1,4K:4
run -mb 64 -cells 1M:1,1M:4,8M:1,8M:4,16M:2:5M
run -mb 32 -kind "$(go env GOROOT)/src/net" -cells 1M:2
