#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; root="$PWD"; d="$(dirname "$root")"
exec 7>resume-df123124-queue.lock; flock -w 3000 7
exec 8>resume-df103-current.lock; flock -w 3000 8
exec 9>native-stage-0329.lock; flock -w 3000 9
base="$root/owner-df123124/upstream/zeros3.go"
test "$(git hash-object "$base")" = 9ad1f5781e42094dc7573beacee8df0a469fac7a
out="$root/lr1180/raw"
mkdir -p "$out"
files=(ma3434/fixture/curl-{8.19.0,8.20.0,8.23.0,8.24.0}.tar.gz ma3446/fixture/cmake-{4.3.5,4.3.6}.tar.gz)
expected=(2a2c11db4c122691aa23b4363befda1bfd801770bfebf41e1d21cee4f2ab0f71 fc5819cad3f9f5482669adcdc49a782c15f36d2a0715b395b06d9173593d2dc0 e3de77cfa6367083c776a26647fc9f633b538c06c3baa73d931a252ac8f72b49 879678355aba249bff88332d297dae28c606dbd435720faa52d166c2abf15ef4 8ad1561cac2267e884fad6318349f28c52fd168b0cf0898bec34c794b95c150d 5f5ec0f2ca66b77bbf283279d2970b8dcf80d0423add634a9046f193aaf286ef)
for i in "${!files[@]}"; do
 f="${files[$i]}"
 test "$(sha256sum "$f"|cut -d' ' -f1)" = "${expected[$i]}"
done
sha256sum "${files[@]}" >"$out/corpora.sha256"
t="$(mktemp -d /tmp/zs-wide-extrema.XXXXXX)"
trap 'rm -rf -- "$t"' EXIT
export GOCACHE="$d/cache" GOTOOLCHAIN=local GOMAXPROCS=2 PATH="$d/toolchain/go/bin:$PATH" GO111MODULE=off GOFLAGS="-p=1 -buildvcs=false"
python3 - "$base" "$t/reference.go" <<'PY'
from pathlib import Path
import sys,re
a,b=map(Path,sys.argv[1:])
s=a.read_text()
constants=[]
for k in ("cdcMinChunkSize","cdcTargetChunkSize","cdcMaxChunkSize","cdcMaskS","cdcMaskL","cdcGearSeed","cdcMaskLookback"):
  match=re.search(r"(?m)^(?:const )?\s*"+k+r"\s*=\s*([^\n]+)",s)
  assert match,k
  constants.append(f"const {k} = {match[1]}")
i=s.index("var gearTable =")
j=s.index("// cdcMaskLookback",i)
b.write_text('package main\nimport ("crypto/sha256";"encoding/binary";"fmt")\n'+"\n".join(constants)+"\n"+s[i:j])
PY
cp lr1180/probe.go "$t"
. ./run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr1180/probe.go "$t/reference.go" |cut -d' ' -f1 |tr '\n' ';');$(sha256sum "$out/corpora.sha256")"
for i in "${!files[@]}"; do files[$i]="$root/${files[$i]}";done
( cd "$t"
 for mode in tar gz; do
  run_phase "$mode" "$out/$mode.log" go run probe.go reference.go "${files[@]}" "$mode"
 done
)
printf '0\n' >lr1180/run.exit
