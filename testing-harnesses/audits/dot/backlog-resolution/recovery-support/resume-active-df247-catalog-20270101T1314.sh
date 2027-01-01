#!/usr/bin/env bash
# Only after confirmed loss of the previous native queue's command sessions.
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
[[ ${1:-} == --after-confirmed-session-loss ]] || { echo "Only run after verified session loss"; exit 2; }
exec 8>/tmp/zs-restore-coordinator-0404.lock;flock -n 8 || exit 75
if ! flock -n /tmp/native-stage-0329.lock true;then echo "Native worker already active";exit 75;fi
base=/workspace/scratch/59970b1bf780
if [[ -L /tmp/zs-resume ]];then [[ "$(realpath /tmp/zs-resume)" == "$r" ]] || { echo "Existing recovery path differs"; exit 75; }; elif [[ ! -e /tmp/zs-resume ]];then ln -s "$r" /tmp/zs-resume;fi
toolchain="$base/zs-dot.xdz0Ui/toolchain"
catalog="${5:-recovery-support/active-source-catalog-20270101T1314.json}"
if [[ -n ${3:-} ]];then python recovery-support/restore-active-source-20270101T0940.py --revision "$3" --catalog "$catalog" || echo "Partial source restore; remaining stages validate their own inputs";fi
if [[ -n ${4:-} ]];then python recovery-support/restore-active-outcomes-20270101T1314.py --revision "$4" --catalog "$catalog" || { echo "Outcome recovery incomplete: verify current remote receipts before starting native stages";exit 75; };fi
# Use exact durable archives not a new PyPI API snapshot. Ref can be a
# verified immutable commit containing the archived fixture paths.
python recovery-support/restore-active-fixtures-20270101T0935.py --revision "${2:-audit/dot}" --toolchain "$toolchain" || echo "Some exact fixture recovery failed; unrelated stages may still run"
python recovery-support/verify-frozen-pypi-sqlite-20270101T0935.py || echo "Frozen PyPI/SQLite reconstruction not complete; fixture-dependent runners validate exact input"
export PATH="$toolchain/go/bin:$PATH" GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31 GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35
mkdir -p "$GOCACHE" "$TMPDIR"
test "$("$toolchain/go/bin/go" version)" = "go version go1.27.0 linux/amd64" || exit 75
pyarrow_ok=0
if python -c 'import pyarrow;assert pyarrow.__version__=="25.0.1"';then pyarrow_ok=1
else
 if python -m pip install --no-cache-dir --target /tmp/zs-pyarrow2501 pyarrow==25.0.1 && PYTHONPATH="/tmp/zs-pyarrow2501" python -c 'import pyarrow;assert pyarrow.__version__=="25.0.1"';then
  export PYTHONPATH="/tmp/zs-pyarrow2501${PYTHONPATH:+:$PYTHONPATH}"
  pyarrow_ok=1
 fi
fi
zstd_ok=0;if zstd --version | grep -q 'v1.5.7';then zstd_ok=1;fi
mapfile -t runners < <(python - "$catalog" <<'PYR'
import json,re,sys
m=json.load(open(sys.argv[1]))
for r in m["runners"]:
    assert re.fullmatch(r"run-[0-9]+-[a-z0-9-]+\.sh",r),r
    print(r)
PYR
)
[[ ${#runners[@]} -gt 0 ]] || exit 75
for script in "${runners[@]}";do
 if [[ ( "$script" == run-5140-* || "$script" == run-5151-* || "$script" == run-5167-* || "$script" == run-5183-* || "$script" == run-5188-* ) && "$pyarrow_ok" != 1 ]];then echo "Defer $script until pinned PyArrow is available";continue;fi
 if [[ "$script" == run-5142-* && "$zstd_ok" != 1 ]];then echo "Defer $script until pinned Zstd1.5.7 is available";continue;fi
 echo "Resume $script";set +e;bash "recovery-support/$script";rc=$?;set -e;echo "Result $script $rc"
done
