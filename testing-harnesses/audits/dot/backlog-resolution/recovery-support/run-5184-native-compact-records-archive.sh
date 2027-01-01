#!/usr/bin/env bash
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
out=studies/5184/out
export GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 ZS_ROOT5184="$r"
mkdir -p "$GOCACHE" "$TMPDIR" "$out"
exec 9>/tmp/native-stage-0329.lock;flock 9
test ! -f "$out/qualification.exit" || exit "$(cat "$out/qualification.exit")"
test "$(cat studies/5175/out/native-reference.exit)" = 0
if ! test -f owner251/zeros3.go || ! test -f owner251/zeros3_df45_test.go;then
 python - <<'PY'
import pathlib,urllib.request,hashlib
p=pathlib.Path('owner251');p.mkdir(exist_ok=True)
for name,h in [('zeros3.go','fe52c5a3770d51fdefb808aeb18a7dd10b1547a103d59877e0af5833fbe23ea4'),('zeros3_df45_test.go','585702b1771198f891434700d70d4c93ba2406d5faf86ad4f515fc485bcbfffb')]:
 q=p/name
 if not q.exists():
  b=urllib.request.urlopen('https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/7498f738db0ae013e84d3e32864b54b44660912d/'+name,timeout=60).read()
  assert hashlib.sha256(b).hexdigest()==h;q.write_bytes(b)
PY
fi
test "$(git hash-object owner251/zeros3.go)" = c6317f4abacfed766782500b29789913bf1ebf07
test "$(git hash-object owner251/zeros3_df45_test.go)" = 9a02db6a1c7d7f0f9a0a6da2ddec31ad8921948e
sha256sum -c "$out/inputs-preflight.sha256"
tool=/tmp/zs-go1275
if ! test -x "$tool/go/bin/go";then
 mkdir -p "$tool";z=$(mktemp /tmp/go1275.XXXXXX.tar.gz);trap 'rm -f -- "$z"' EXIT
 curl --fail --location --retry 2 --max-time 180 -sS https://go.dev/dl/go1.27.5.linux-amd64.tar.gz -o "$z"
 printf '174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  %s\n' "$z"|sha256sum -c -
 test "$(stat -c%s "$z")" = 70771336
 tar -xzf "$z" -C "$tool";rm -f "$z";trap - EXIT
fi
export PATH="$tool/go/bin:$PATH";test "$(go version)" = 'go version go1.27.5 linux/amd64'
export ZS_OLD_ARCHIVE5184=/tmp/zs-old-owner251-archive
if ! test -x "$ZS_OLD_ARCHIVE5184";then
 if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
 go build -trimpath -o "$ZS_OLD_ARCHIVE5184" owner251/zeros3.go >"$out/old-build.txt" 2>&1
fi
sha256sum "$ZS_OLD_ARCHIVE5184" | awk '{print $1}' >"$out/old-cli-sha.txt"
if test "$(df -B1 --output=avail /tmp|tail -1|tr -d ' ')" -lt 1800000000;then go clean -cache;fi
bash recovery-support/qualify-independent-large-holdout-granular-resume-20261229.sh owner251/zeros3.go c6317f4abacfed766782500b29789913bf1ebf07 studies/5184 '^TestArchiveCompact(Production|CLIHelper)5184$' studies/5184/producer_guard251_selected_test.go owner_helpers1467_test.go "$out"
