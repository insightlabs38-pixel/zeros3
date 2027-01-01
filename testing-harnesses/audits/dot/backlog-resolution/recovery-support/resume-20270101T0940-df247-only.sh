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
if [[ -n ${3:-} ]];then python recovery-support/restore-active-source-20270101T0940.py --revision "$3" || echo "Partial source restore; remaining stages validate their own inputs";fi
if [[ -n ${4:-} ]];then python recovery-support/restore-active-outcomes-20270101T0940.py --revision "$4" || { echo "Outcome recovery incomplete: verify current remote receipts before starting native stages";exit 75; };fi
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
for script in run-5124-native-record-lock-stable-cohort.sh run-5125-native-plan-cache-overflow.sh run-5126-native-read-cache-retention.sh run-5119-native-record-workspace-changes.sh run-5127-native-targeted-leaf-recipes.sh run-5128-native-cold-domain-reference.sh run-5129-native-warm-metadata-reference.sh run-5130-native-nested-projection.sh run-5131-native-summary-query.sh run-5133-native-derived-capture-reference.sh run-5134-native-grouped-posting-codec.sh run-5136-native-derived-partition-invalidation.sh run-5139-native-adaptive-derived-ranges.sh run-5140-native-typed-parquet-endpoint.sh run-5141-native-bounded-record-export.sh run-5142-native-selective-zstd-maintenance.sh run-5143-native-record-lock-permanent-index.sh;do
 if [[ "$script" == run-5140-* && "$pyarrow_ok" != 1 ]];then echo "Defer $script until pinned PyArrow is available";continue;fi
 if [[ "$script" == run-5142-* && "$zstd_ok" != 1 ]];then echo "Defer $script until pinned Zstd1.5.7 is available";continue;fi
 echo "Resume $script";set +e;bash "recovery-support/$script";rc=$?;set -e;echo "Result $script $rc"
done
