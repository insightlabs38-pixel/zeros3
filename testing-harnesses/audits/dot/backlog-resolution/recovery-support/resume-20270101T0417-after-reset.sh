#!/usr/bin/env bash
# Explicit reset-only continuation; do not use while existing native queue is live.
set -euo pipefail
r=$(realpath "$(dirname "$0")/..");cd "$r"
[[ ${1:-} == --after-confirmed-session-loss ]] || { echo "Only run after verified session loss";exit 2; }
exec 8>/tmp/zs-restore-coordinator-0404.lock;flock -n 8 || exit 75
# This probe prevents starting a second worker while an active stage holds the lock.
# The caller must also confirm the previous queued command sessions have ended.
if ! flock -n /tmp/native-stage-0329.lock true;then echo "Existing native worker active; no duplicate";exit 75;fi
base=/workspace/scratch/59970b1bf780
export PATH="$base/zs-dot.xdz0Ui/toolchain/go/bin:$PATH" GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 GOCACHE=/tmp/zs-dec31-gocache TMPDIR=/tmp/zs-native-stage-dec31
mkdir -p "$GOCACHE" "$TMPDIR"
test "$(git hash-object owner243/zeros3.go)" = 6f5741f0d18cad7c1c7cc4a8ace186d51525c23b
# Do not overwrite prior experimental measurements. Recreate only missing
# fixture bytes with the pinned producer, and verify the exact content before
# starting any dependent tests.
restore_parquet5035() {
if ! sha256sum -c --quiet <(grep '/tmp/zs-parquet5035/' studies/5051/out/inputs-preflight.sha256);then
  python studies/5035/produce.py /tmp/zs-parquet5035 > /tmp/zs-recovery5035.jsonl || return 1
  sha256sum -c <(grep '/tmp/zs-parquet5035/' studies/5051/out/inputs-preflight.sha256)
fi
}
if ! (set -e; restore_parquet5035);then echo "Fixture recovery restore_parquet5035 failed; continue unrelated studies";fi
restore_select5039() {
if ! sha256sum -c --quiet <(grep '/tmp/zs-select5039/' studies/5055/out/inputs-preflight.sha256);then
  python studies/5039/fetch.py /tmp/zs-select5039 > /tmp/zs-recovery5039-source.json || return 1
  # Execute precisely the native-fixture generation prefix; no repeated
  # 32-arm codec research. The original source script is unchanged.
  python - "$r" "$base/zs-dot.xdz0Ui/toolchain/go" <<'PY' > /tmp/zs-recovery5039-producer.jsonl || return 1
import pathlib,sys
r=pathlib.Path(sys.argv[1]);go=sys.argv[2]
p=r/'studies/5039/reference.py'
src=p.read_text().split(" for mode in ('one-percent-scatter'",1)[0]
sys.argv=[str(p),'/tmp/zs-select5039',go];exec(compile(src,str(p),'exec'),{'__file__':str(p),'__name__':'__main__'})
PY
  python - <<'PY' || return 1
import json,pathlib,hashlib
rows=[json.loads(l) for l in pathlib.Path('studies/5039/out/reference.jsonl').read_text().splitlines()]
for x in rows:
 if x['kind']=='native_fixture':
  p=pathlib.Path('/tmp/zs-select5039')/x['file'];assert hashlib.sha256(p.read_bytes()).hexdigest()==x['sha'],p
PY
  rm -f /tmp/zs-select5039/owid.csv
fi
}
if ! (set -e; restore_select5039);then echo "Fixture recovery restore_select5039 failed; continue unrelated studies";fi
restore_fallback5051() {
if ! sha256sum -c --quiet <(grep '/tmp/zs-runs5051/' studies/5051/out/inputs-preflight.sha256);then
 python studies/5051/prepare.py /tmp/zs-runs5051 > /tmp/zs-recovery5051.jsonl || return 1
 sha256sum -c <(grep '/tmp/zs-runs5051/' studies/5051/out/inputs-preflight.sha256)
fi
}
if ! (set -e; restore_fallback5051);then echo "Fixture recovery restore_fallback5051 failed; continue unrelated studies";fi
# Exact 5040 NONE outputs are needed by 5055, but do not rerun the complete
# 96-arm reference if missing. The caller can use the focused stock producer
# script next; missing-dependent stage errors do not stop unrelated work.
restore_stock5040() {
if ! sha256sum -c --quiet <(grep '/tmp/zs-select5040/' studies/5055/out/inputs-preflight.sha256);then
 bash recovery-support/replay-5040-stock-only.sh
fi
}
if ! (set -e; restore_stock5040);then echo "Fixture recovery restore_stock5040 failed; continue unrelated studies";fi
restore_pred5043() {
if ! sha256sum -c --quiet <(grep '/tmp/zs-pred5043/' studies/5062/out/inputs.sha256);then
 # Pin the external DuckDB version already used by the source study; if no
 # local installation survives, reacquire that package in scratch only.
 if ! test -d /tmp/zs-duckdb-dec31;then python -m pip install --no-cache-dir --target /tmp/zs-duckdb-dec31 duckdb==1.5.0 || return 1;fi
 PYTHONPATH=/tmp/zs-duckdb-dec31 python studies/5043/reference.py /tmp/zs-select5039 /tmp/zs-pred5043 > /tmp/zs-recovery5043.jsonl || return 1
 sha256sum -c <(grep '/tmp/zs-pred5043/' studies/5062/out/inputs.sha256)
fi
}
if ! (set -e; restore_pred5043);then echo "Fixture recovery restore_pred5043 failed; continue unrelated studies";fi
restore_parent5047() {
if ! test -f replay5047/zeros3.go;then
 mkdir -p replay5047 || return 1;cp owner243/zeros3.go replay5047/zeros3.go || return 1
 (cd replay5047;patch --fuzz=0 -p1 < ../studies/5047/out/candidate.patch) || return 1
fi
test "$(git hash-object replay5047/zeros3.go)" = c8f167cb40fe561d8f55d7b07f2de8852b0e4b25
}
if ! (set -e; restore_parent5047);then echo "Fixture recovery restore_parent5047 failed; continue unrelated studies";fi
restore_source5060() {
if ! test -f replay5060/zeros3.go;then
 mkdir -p replay5060 || return 1;python studies/5060/instrument.py owner243/zeros3.go replay5060/zeros3.go || return 1
fi
test "$(git hash-object replay5060/zeros3.go)" = "$(cat studies/5060/out/instrumented-engine.txt)"
}
if ! (set -e; restore_source5060);then echo "Fixture recovery restore_source5060 failed; continue unrelated studies";fi
if ! sha256sum -c --quiet <(grep '/tmp/zs-derive5063/' studies/5064/out/inputs-preflight.sha256);then
 if python studies/5063/reference.py /tmp/zs-select5039 /tmp/zs-derive5063 > /tmp/zs-recovery5063.jsonl;then
  sha256sum -c <(grep '/tmp/zs-derive5063/' studies/5064/out/inputs-preflight.sha256) || echo "5064 exact fixture check failed; other stages continue"
 else echo "5064 producer unavailable; other stages continue";fi
fi
# Missing-only stages; preserve explicit failures and continue other studies.
# Each actual runner takes the same native lock and verifies its own inputs.
for script in  run-5051-native-position-run-selection.sh  run-5052-puffin-range-cardinality.sh  run-5053-java-v3-reference.sh  run-5055-native-parquet-auto-singlepage.sh  run-5058-native-record-catalog-streaming-reference.sh  run-5060-native-lzrc-pace-reference.sh  run-5061-native-record-transfer-reference.sh  run-5062-native-predicate-table-reference.sh  run-5051-fallback-only.sh \
 run-5064-native-derived-parquet-projection.sh;do
 echo "Resume $script"
 set +e
 bash "recovery-support/$script"
 rc=$?
 set -e
 echo "Result $script $rc"
done
