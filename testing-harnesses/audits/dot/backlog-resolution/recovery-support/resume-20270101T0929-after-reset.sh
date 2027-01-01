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
if { ! test -f studies/5051/out/fallback-only/qualification.exit || ! test -f studies/5074/out/native-reference.exit; } && ! (set -e; restore_parquet5035);then echo "Fixture recovery restore_parquet5035 failed; continue unrelated studies";fi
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
if { ! test -f studies/5062/out/external.exit || ! test -f studies/5064/out/external.exit || ! test -f studies/5087/out/native-reference.exit || ! test -f studies/5094/out/qualification.exit; } && ! (set -e; restore_select5039);then echo "Fixture recovery restore_select5039 failed; continue unrelated studies";fi
restore_fallback5051() {
if ! sha256sum -c --quiet <(grep '/tmp/zs-runs5051/' studies/5051/out/inputs-preflight.sha256);then
 python studies/5051/prepare.py /tmp/zs-runs5051 > /tmp/zs-recovery5051.jsonl || return 1
 sha256sum -c <(grep '/tmp/zs-runs5051/' studies/5051/out/inputs-preflight.sha256)
fi
}
if { ! test -f studies/5051/out/fallback-only/qualification.exit || ! test -f studies/5087/out/native-reference.exit || ! test -f studies/5094/out/qualification.exit; } && ! (set -e; restore_fallback5051);then echo "Fixture recovery restore_fallback5051 failed; continue unrelated studies";fi
restore_pred5043() {
if ! sha256sum -c --quiet <(grep '/tmp/zs-pred5043/' studies/5062/out/inputs.sha256);then
 # Pin the external DuckDB version already used by the source study; if no
 # local installation survives, reacquire that package in scratch only.
 if ! test -d /tmp/zs-duckdb-dec31;then python -m pip install --no-cache-dir --target /tmp/zs-duckdb-dec31 duckdb==1.5.0 || return 1;fi
 PYTHONPATH=/tmp/zs-duckdb-dec31 python studies/5043/reference.py /tmp/zs-select5039 /tmp/zs-pred5043 > /tmp/zs-recovery5043.jsonl || return 1
 sha256sum -c <(grep '/tmp/zs-pred5043/' studies/5062/out/inputs.sha256)
fi
}
if ! test -f studies/5062/out/external.exit && ! (set -e; restore_pred5043);then echo "Fixture recovery restore_pred5043 failed; continue unrelated studies";fi
restore_source5060() {
if ! test -f replay5060/zeros3.go;then
 mkdir -p replay5060 || return 1;python studies/5060/instrument.py owner243/zeros3.go replay5060/zeros3.go || return 1
fi
test "$(git hash-object replay5060/zeros3.go)" = "$(cat studies/5060/out/instrumented-engine.txt)"
}
if ! test -f studies/5068/out/native-reference.exit && ! (set -e; restore_source5060);then echo "Fixture recovery restore_source5060 failed; continue unrelated studies";fi
if ! test -f studies/5064/out/external.exit && ! sha256sum -c --quiet <(grep '/tmp/zs-derive5063/' studies/5064/out/inputs-preflight.sha256);then
 if python studies/5063/reference.py /tmp/zs-select5039 /tmp/zs-derive5063 > /tmp/zs-recovery5063.jsonl;then
  sha256sum -c <(grep '/tmp/zs-derive5063/' studies/5064/out/inputs-preflight.sha256) || echo "5064 exact fixture check failed; other stages continue"
 else echo "5064 producer unavailable; other stages continue";fi
fi
if ! test -f studies/5073/out/qualification.exit && ! sha256sum -c --quiet studies/5073/out/inputs-preflight.sha256;then
 if ! sha256sum -c --quiet studies/5072/out/inputs.sha256;then
  python studies/5072/fetch.py > /tmp/zs-recovery5072.jsonl || echo "5072 producer recovery failed; continue unrelated stages"
 fi
 if python studies/5073/produce.py > /tmp/zs-recovery5073.jsonl;then
  cmp /tmp/zs-recovery5073.jsonl studies/5073/out/oracle.jsonl && sha256sum -c studies/5073/out/inputs-preflight.sha256 || echo "5073 exact producer check failed; continue unrelated stages"
 else echo "5073 fixture recovery failed; continue unrelated stages";fi
fi

if ! test -f studies/5074/out/native-reference.exit;then
 mkdir -p replay5074
 if ! test -f replay5074/zeros3.go;then python studies/5074/instrument.py owner243/zeros3.go replay5074/zeros3.go || echo "5074 instrument reconstruction failed";fi
 test "$(git hash-object replay5074/zeros3.go)" = "$(cat studies/5074/out/instrumented-engine.txt)" || echo "5074 exact instrument check failed; continue other stages"
fi

if { ! test -f studies/5079/out/qualification.exit || ! test -f studies/5082/out/native-reference.exit; } && { ! sha256sum -c --quiet studies/5079/out/inputs-preflight.sha256 || ! sha256sum -c --quiet studies/5076/out/inputs.sha256; };then
 if ! sha256sum -c --quiet studies/5076/out/inputs.sha256;then
  python studies/5076/fetch.py > /tmp/zs-recovery5076.jsonl || echo "5076 fixture recovery failed; continue unrelated stages"
 fi
 if ! test -d /tmp/zs-fastavro5053;then python -m pip install --no-cache-dir --target /tmp/zs-fastavro5053 fastavro==1.12.1 || echo "fastavro recovery failed";fi
 if PYTHONPATH=/tmp/zs-fastavro5053 python studies/5077/pairs.py > /tmp/zs-recovery5077.txt;then
  sha256sum -c studies/5079/out/inputs-preflight.sha256 || echo "5079 exact pair check failed; continue unrelated stages"
 else echo "5079 pair recovery failed; continue unrelated stages";fi
fi

if { ! test -f studies/5087/out/native-reference.exit || ! test -f studies/5094/out/qualification.exit; } && ! sha256sum -c --quiet studies/5076/out/inputs.sha256;then
 python studies/5076/fetch.py > /tmp/zs-recovery5076.jsonl || echo "5076 fixture recovery failed; other stages continue"
fi

if ! test -f owner247/zeros3.go;then
 python recovery-support/fetch-owner247-20270101T0525.py >/tmp/zs-recovery-owner247.jsonl || echo "DF247 exact source recovery failed; continue prior-qualified studies"
fi

# Missing-only stages; preserve explicit failures and continue other studies.
# Each actual runner takes the same native lock and verifies its own inputs.
for script in run-5100-native-record-capture-transfer.sh run-5107-native-tree-subtree-conditions.sh run-5110-native-prefix-count-query.sh run-5111-native-typed-arrow-endpoint.sh run-5112-native-record-lock-fast-release.sh run-5113-native-legacy-nested-projection.sh run-5114-native-record-leaf-recipe.sh run-5115-native-typed-join-modes.sh run-5116-native-typed-range-summary.sh run-5117-native-record-head-transform.sh run-5118-native-tree-subtree-absence.sh run-5120-native-typed-parquet-fragments.sh run-5122-native-streaming-record-diff.sh run-5123-native-selective-zstd-pricing.sh run-5124-native-record-lock-stable-cohort.sh run-5125-native-plan-cache-overflow.sh run-5126-native-read-cache-retention.sh run-5119-native-record-workspace-changes.sh run-5127-native-targeted-leaf-recipes.sh run-5128-native-cold-domain-reference.sh run-5129-native-warm-metadata-reference.sh run-5130-native-nested-projection.sh run-5131-native-summary-query.sh run-5133-native-derived-capture-reference.sh run-5134-native-grouped-posting-codec.sh run-5136-native-derived-partition-invalidation.sh run-5139-native-adaptive-derived-ranges.sh run-5140-native-typed-parquet-endpoint.sh run-5141-native-bounded-record-export.sh run-5142-native-selective-zstd-maintenance.sh;do
 echo "Resume $script"
 set +e
 bash "recovery-support/$script"
 rc=$?
 set -e
 echo "Result $script $rc"
done
