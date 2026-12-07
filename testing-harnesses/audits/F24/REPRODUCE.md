# Reproducing F24

Linux amd64 with ptrace allowed for your own children, `strace`, `prlimit`, `unshare -m` (private tmpfs
mounts), Python 3.11+, Go able to fetch go1.27.0 (`GOTOOLCHAIN=auto`). Use a scratch directory with about
10 GB free for the 10^6-object stores; everything else is small. Nothing here touches a real bucket.

## 1. Build (once per revision)

```
git clone https://github.com/insightlabs38-pixel/zeros3 z && cd z
git worktree add --detach ../src49 a43758fb9a605e0da132f2e5d9fc9589ea12a7dc
(cd ../src49 && sha256sum zeros3.go)        # 125c8761766169172da147656111cc47c64c3e6259f72a2c33b3267d2d2d8f5f
mkdir -p ~/bin
(cd ../src49 && go build -o ~/bin/zeros3-df49 .)
git worktree add --detach ../src48 3ab035dd3ea4498716bac3b1bdce51359120dfa5 && (cd ../src48 && go build -o ~/bin/zeros3-df48 .)
git worktree add --detach ../src39 a87a40f2 && (cd ../src39 && go build -o ~/bin/zeros3-df39 .)
A=testing-harnesses/audits/F24/code      # from a checkout of audit/df-f7-f14
for t in f24c f24cut f24net; do (cd $A/$t && go build -o ~/bin/$t .); done
```

The two `.sh` wrappers exec `/home/user/f24/code/*.py`; edit that path to your checkout. All scripts read `ZBIN` (engine binary, default ~/bin/zeros3-df49), `W` (scratch dir), `BIN` (tool dir)
and `PORT`. Give each concurrent run its own `W` and `PORT`.

## 2. Lanes (each writes `*.matrix.jsonl` and `check.json` under `W`)

```
cd $A
# D1 local durability
for c in kill-all kill-barrier kill-fresh kill-second kill-off-wm kill-sync-wm errno-EIO-fsync errno-EIO-all errno-ENOSPC-all; do W=~/w/d1s-$c python3 d1_serve.py $c; done
W=~/w/d1 python3 d1_cli.py                 # seal unseal prune gc repack compact seal2 unseal2 cuts
W=~/w/d1b python3 d1_boot.py               # torn tails, watermark and sealed-history damage
W=~/w/d1c python3 d1_compat.py             # older binaries, feature raise with shared readers
W=~/w/d1p python3 d1_power.py              # power-loss persistence model (strace)
# D2 maintenance
for c in online-kill online-errno-EIO online-errno-ENOSPC; do W=~/w/d2b python3 d2_maint.py $c; done
SEEDS=1,2,3 W=~/w/d2d python3 d2_damage.py scheduled-flip ; W=~/w/d2d python3 d2_damage.py explicit-flip explicit-trunc explicit-gone scheduled-tail scheduled-trunc scheduled-gone
# D3 remote (loopback S3 backend + f24net proxy)
W=~/w/d3 python3 d3_remote.py setup
W=~/w/d3 python3 d3_remote.py lane offload-barrier offload-net recall-barrier recall-net collect-barrier collect-net \
  bkcreate-barrier bkcreate-net bkrelease-barrier bkrelease-net takeover-barrier takeover-net
W=~/w/d3f python3 d3_remote.py faults lostack-bkcreate lostack-release lostack-takeover lostack-offload lostack-collect read identity mpu mpu2
# D4 resources
sh d4_space.sh 64m                         # d4_space.py inside a private 64 MiB tmpfs (unshare -m)
W=~/w/d4l python3 d4_limits.py aborts nofile-24 nofile-48 nofile-96 gomemlimit-32 as-256 as-512 as-1024 as-2048
# D7 recovery cost
W=~/w/d7 python3 d7_cost.py 10000 100000 1000000
W=~/w/d7 python3 d7_deep.py 1000000 ; W=~/w/d7 python3 d7_oom.py 1536 2560 4096
# F24-001
ZBIN=~/bin/zeros3-df49 W=~/w/vid49 bash vid24.sh ; ZBIN=~/bin/zeros3-df49 W=~/w/vidprune bash vid24_prune.sh
```

`N` (samples per lane) and `RSEED` default to the values used here; the exact reached boundary of every row is
in its `reached` field, so a rerun can target the same ordinals.

## 3. Holdout (frozen in HOLDOUT.md)

```
W=~/w/holdout/h1 python3 h1_seq.py ; W=~/w/holdout/h2 python3 h2_after_remote.py
W=~/w/holdout/h3 python3 h3_concurrent.py ; python3 h3b_recheck.py
sh h4.sh 64m m64 ; sh h4.sh 64m m64r ; H4_PUT_EVERY=1 sh h4.sh 64m m64d ; sh h4.sh 256m m256
W=~/w/holdout/h5 python3 h5_old.py ; python3 h5_sealed.py
SRC=../src49 OUT=~/w/holdout/h7 bash h7.sh
```

Mutants: in a fresh detached worktree at a43758fb, `git apply patches/mutants/M<n>.diff`, build
`zeros3-m<n>`, and rerun the lane HOLDOUT.md names with `ZBIN` pointing at it. M1 applies on top of the
F24-001 patch and is checked with `go test -run TestObjectVersionIDQueryRefused`. The post-freeze M2 sweep is
`W=~/w/holdout/h6/m2 python3 h6_m2_sweep.py`. Never run a mutant outside scratch.

## 4. Patch

```
cd ../src49 && git apply --check ../<audit>/patches/F24-001-versionid-refusal.patch && git apply ../<audit>/patches/F24-001-versionid-refusal.patch
go vet . && go test -count=1 -run 'TestObjectVersionIDQueryRefused|TestDF39|TestDF48|TestDF49|TestFB01R|TestDF38' .
go test -count=1 -run TestAuthority . && scripts/validate.sh vectors fast
```

## 5. Tables

```
python3 code/raw_sync.py ~/w raw            # copies compact receipts (no stores) into raw/
python3 code/fault_matrix.py raw FAULT_MATRIX.tsv
python3 code/recovery_cost.py raw RECOVERY_COST.tsv
python3 code/findings_table.py .            # FINDINGS.tsv and FINDINGS.jsonl
```
