#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
root="$PWD"
cd ma3361
mkdir -p raw
bash "$root/run-tools/bootstrap-df103-go.sh" >raw/present.log
grep -Fxq 'Verified existing go version go1.27.0 linux/amd64' raw/present.log
testroot="$(mktemp -d /tmp/zeros3-toolchain-control.XXXXXX)"
trap 'rm -rf -- "$testroot"' EXIT
mkdir -p "$testroot"/{audit/run-tools,toolchain/go/bin}
cp "$root/run-tools/bootstrap-df103-go.sh" "$testroot/audit/run-tools/"
printf '#!/bin/bash\necho "go version go1.26.0 linux/amd64"\n' >"$testroot/toolchain/go/bin/go"
chmod +x "$testroot/toolchain/go/bin/go"
pin="$(sha256sum "$testroot/toolchain/go/bin/go")"
if bash "$testroot/audit/run-tools/bootstrap-df103-go.sh" >raw/wrong.log 2>&1;then exit 4;fi
grep -Fq 'left unchanged' raw/wrong.log
test "$(sha256sum "$testroot/toolchain/go/bin/go")" = "$pin"
cat >raw/receipt.log <<'END'
Exact installed compiler reused. Mismatched compiler rejected without replacement.
END
printf '0\n' >run.exit
