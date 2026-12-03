# F16 reproduction

From a clean clone; `A=testing-harnesses/audits/F16` on branch `audit/df-f7-f14`. Go 1.27.0, Python 3 with
sqlite3, curl. Nothing below writes outside `$W`.

## 1. Engine worktree at the pin and binaries
```
git fetch origin research/next
git worktree add --detach /tmp/eng 89cf2f4aa700d6db8748e8fdde39de115e260e43
cp $A/code/zeros3_f16_*_test.go /tmp/eng/
cd /tmp/eng
go build -o $W/bin/zeros3-89cf2f4 .
go test -c -tags 'f16ot f16cost' -o $W/bin/f16.test .
go vet -tags 'f16ot f16cost' .
```
The test files only add build-tagged tests; the engine source is unchanged.

## 2. Inputs (version-pinned, digests checked)
```
python3 -I $A/code/fetch_f16.py $W/corpus dev        # npmA, jsonA, ts-js, rnd (F15 pins)
python3 -I $A/code/fetch_f16.py $W/holdout holdout   # H-npm, H-json, H-ver (frozen in HOLDOUT.md)
python3 -I $A/code/fetch_f16.py $W/holdout2 holdout2 # H-json2 (deviation D1)
```
Each run writes `manifest-*.tsv` with every object's SHA-256; compare with the receipts in HOLDOUT.md.

## 3. OT-1 correctness
```
$W/bin/f16.test -test.run 'TestF16OT(Model|Crash|Damage)$' -test.count=1 -test.v
```
Expected: PASS (about 30 s). Model seeds 6-7 and `TestF16OTDamage/value-direct` cover OT-1b.

## 4. Dev panel
```
E=$W/bin/f16.test C=$W/corpus W=$W OUT=$W/raw/cost.jsonl FAMS="jsonA npmA ts-js rnd" bash $A/code/run_engine_cost.sh
for f in jsonA npmA; do for l in v1 bin; do
  Z=$W/bin/zeros3-89cf2f4 bash $A/code/cold_rebalance.sh $W/stores/$f-$l $W/stores/cold-$f-$l >> $W/raw/engine_cold.txt
  F16_CORPUS=$W/corpus F16_FAMILY=$f F16_STORE=$W/stores/cold-$f-$l F16_OUT=$W/raw/engine_cold_read.jsonl \
    F16_LANE=$l F16_LABEL=cold $W/bin/f16.test -test.run 'TestF16Measure$' -test.count=1
done; done
T=$W/bin/f16.test C=$W/corpus W=$W OUT=$W/raw/ot.jsonl FAMS="jsonA npmA ts-js rnd" bash $A/code/run_ot_matrix.sh
python3 $A/code/sumcost.py $W/raw/cost.jsonl; python3 $A/code/sumot.py $W/raw/ot.jsonl
```
Receipts: raw/cost-dev.jsonl, raw/engine_cold.txt, raw/engine_cold_read.jsonl, raw/ot-small.jsonl.

## 5. Scale (synthetic 200,000 x ~1 KB)
```
E=$W/bin/f16.test C=- W=$W OUT=$W/raw/cost_scale.jsonl FAMS=synth:200000:1000:16 LANES=v1 bash $A/code/run_engine_cost.sh
printf 'flate-perobj flate 1 65536 0\nflate16k flate 16384 65536 0\nlzrc-perobj-dict lzrc 1 65536 1\n' > $W/m3.txt
T=$W/bin/f16.test C=- W=$W OUT=$W/raw/ot_scale.jsonl FAMS=synth:200000:1000:16 MATRIX=$W/m3.txt bash $A/code/run_ot_matrix.sh
```
Receipts: raw/cost-scale.jsonl, raw/ot-scale.jsonl.

## 6. Frozen holdout
```
B=$W/bin/f16.test Z=$W/bin/zeros3-89cf2f4 H=$W/holdout H2=$W/holdout2 W=$W/h bash $A/code/run_holdout.sh
python3 $A/code/sumholdout.py $W/h/raw
```
Receipts: raw/holdout/ (cost.jsonl, engine_cold*.txt|jsonl, ot.jsonl, holdout_eval.json).

## 7. Churn (20,000 objects; 1 and 16 writers)
```
for sys in engine ot; do for w in 1 16; do
  F16_SYS=$sys F16_STORE=$W/stores/churn-$sys F16_OUT=$W/raw/churn.jsonl F16_N=20000 F16_WRITERS=$w \
    F16_OT_VBLOCK=16384 $W/bin/f16.test -test.run 'TestF16Churn$' -test.count=1
done; done
```
Receipt: raw/churn.jsonl. Engine store breakdown after prune: raw/churn-engine-breakdown.txt.

## 8. Post-holdout runs (OT-1b, history archive, SQLite control, churn with history)
```
B=$W/bin/f16.test D=$W/corpus H=$W/holdout H2=$W/holdout2 W=$W/post bash $A/code/run_post.sh
```
Receipts: raw/post/ (ot.jsonl, sqlite.jsonl, churn.jsonl).

## 9. Engine lanes on H-ver (record, not an acceptance criterion)
```
F15=testing-harnesses/audits/F15/code ENG=/tmp/eng HOLD=$W/holdout W=$W/f15ver Z=$W/bin/zeros3-89cf2f4 \
  bash $A/code/run_hver_lanes.sh
```
Uses F15's unchanged lanes harness (copied into the worktree for the build, then removed). Receipts:
raw/hver/ (lanes.jsonl: hot cdc and def-archive; lanes_cold.txt: after `tier rebalance`).

## 10. Findings tables
```
cd $A && python3 code/mkfindings.py
```

## 11. 10^6 synthetic objects (about 25 minutes; ~2 GB of disk at peak)
```
B=$W/bin/f16.test W=$W/s1m bash $A/code/run_scale1m.sh
```
Receipts: raw/scale1m/ (cost.jsonl: engine v1; ot.jsonl: OT-1b flate-direct and OT-1 flate16k).
