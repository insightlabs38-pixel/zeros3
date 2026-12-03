# F10 reproduce

All commands run from a detached worktree at the audited source, never on the audit branch engine or a user store. Go 1.27.0.

```sh
git worktree add --detach ../src-a477 a477f50
cd ../src-a477
cp <audit>/testing-harnesses/audits/F10/code/zeros3_f10_*_test.go .
go test -c -o ../f10.test .
python3 -I <audit>/testing-harnesses/audits/F10/code/fetch_npm.py ../df20   # npm DF20 fixtures, SHA-checked
```

## F10-001 (plan cache never reclaims unused entries)

```sh
git apply --check <audit>/.../patches/F10-001_plan_cache_reclaims_unused.patch
# before: copy only the new test file onto the pristine base
cp <patch's zeros3_f10_plancache_test.go> . && go test -count=1 -run '^TestF10PlanCacheReclaimsUnusedEntries$' -v .
# expected FAIL: "after an upgrade, unchanged passes never become warm: pass 3 still misses 746"
# after: git apply the patch; the same command PASSES (raw/f10-001_*.log)
```

Lifecycle form (DF24's 8 MiB configuration, upgrade before epoch 6):

```sh
sh code/run_lanes.sh ../f10.test ../df20 ../lanes ../src-a477 churn-b8 churn-off churn
python3 code/summarize.py ../lanes/churn-b8.jsonl     # epochs 6-14: 0 hits, cache 8.39 MB, used <= 0.01 MB
TAG=patched sh code/run_lanes.sh <patched f10.test> ../df20 ../lanes <patched tree> churn-b8
```

## F10-002 (plan cache does not yield space at the free-space floor)

```sh
mkdir -p /tmp/f10space && mount -t tmpfs -o size=128m tmpfs /tmp/f10space   # dedicated, disposable
ZEROS3_F10_SPACE_DIR=/tmp/f10space ZEROS3_F10_OUT=space.jsonl ../f10.test -test.run '^TestF10SpacePressure$' -test.v
# rows: 2 MiB PUT -> 507 while plan-cache holds 13.94 MB; passes give back 0; deleting plan-cache/ admits the PUT
ZEROS3_F10_SPACE_EXPECT=yield ...      # regression mode: FAIL unpatched and with F10-001 alone, PASS with F10-002
```

Patched regression: apply F10-001 then F10-002 on a clean `a477f50` worktree and run
`ZEROS3_F10_SPACE_DIR=/tmp/f10space go test -count=1 -run '^(TestF10PlanCacheYieldsAtFloor|TestF10PlanCacheReclaimsUnusedEntries|TestDF24.*|TestAuthorityPlanCacheNeverHidesPhysicalCorruption)$' .` (raw/verify_focused.log; race: raw/verify_race.log).

## F10-003 (remote disk cache allocation)

```sh
ZEROS3_F10_OUT=rcache.jsonl ../f10.test -test.run '^TestF10RemoteDiskSlots$'
# stride >= 2: allocated_over_data 1.25; bound case stride 4: peak_over_limit 1.24
```

## Lanes, pricing, retention, memory (F10-004..006, ledger)

```sh
sh code/run_lanes.sh ../f10.test ../df20 ../lanes ../src-a477 retain retain-off churn churn-off churn-b8 churn-b24
python3 code/summarize.py ../lanes/*.jsonl
# memory: cgroup v1 limit, with and without GOMEMLIMIT
mkdir /sys/fs/cgroup/memory/f10m && echo $((384<<20)) > /sys/fs/cgroup/memory/f10m/memory.limit_in_bytes
sh -c 'echo $$ > /sys/fs/cgroup/memory/f10m/cgroup.procs; GOMEMLIMIT=320MiB TAG=mem384 exec sh code/run_lanes.sh ../f10.test ../df20 ../lanes-mem ../src-a477 retain'
```

## Scaling and profile

```sh
ZEROS3_DF24_SCALE=64,256,1024 ZEROS3_DF20_OUT=scale.jsonl ../a477.test -test.run '^TestDF24Scale$'     # DF24's own ladder
ZEROS3_F10_SCALE=1024 ZEROS3_F10_UPGRADES=5 ZEROS3_F10_AFTER=2 \
  ZEROS3_DF20_OUT=unpatched.jsonl ../f10.test -test.run '^TestF10Scale$' -test.timeout 3h      # raw/upgrades/unpatched.jsonl
ZEROS3_F10_SCALE=1024 ZEROS3_F10_UPGRADES=5 ZEROS3_F10_AFTER=3 \
  ZEROS3_DF20_OUT=patched.jsonl <F10-001 f10.test> -test.run '^TestF10Scale$' -test.timeout 3h # raw/upgrades/patched.jsonl
ZEROS3_F10_SCALE=256,1024 ZEROS3_F10_PROFILE_DIR=prof ZEROS3_DF20_OUT=scale.jsonl \
  ../f10.test -test.run '^TestF10Scale$'                                                        # raw/profile/
go tool pprof -top -cum -nodecount=40 ../f10.test prof/unchanged-1024.pprof
```

Receipts: `raw/receipts.jsonl`, `raw/lanes/receipts.jsonl` (DF20/run.py: revision, source hashes, wall, CPU, peak RSS, exit).
