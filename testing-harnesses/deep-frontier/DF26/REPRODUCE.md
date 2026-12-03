# DF26 reproduction

```sh
# portable unit and HTTP tests (always run in the root suite)
go test -count=1 -run 'TestDF26|TestFB01WriterRollback' .
go test -count=1 -race -run 'TestDF26' .

# real ENOSPC on a small dedicated filesystem (root needed for mount)
mkdir -p /tmp/df26t && mount -t tmpfs -o size=24m tmpfs /tmp/df26t
ZEROS3_DF26_FULL=/tmp/df26t go test -count=1 -v -run 'TestDF26DiskFullRecovery|TestDF26RemoteLowDisk' . | grep DF26_RECEIPT
for s in $(seq 1 16); do rm -rf /tmp/df26t/*
  ZEROS3_DF26_FULL=/tmp/df26t ZEROS3_DF26_SEED=$s ZEROS3_DF26_ROUNDS=40 go test -count=1 -v -run TestDF26FullChurn . | grep DF26_RECEIPT
done
# control: in maintFitSpace, change `err != nil` to `err != nil && false`, rebuild, repeat seeds 1-8

# memory bound (no other load); slots 0 = default, -1 = unbounded
for slots in -1 0 -1 0; do ZEROS3_DF26_MEM=1 ZEROS3_DF26_SLOTS=$slots go test -count=1 -v -run TestDF26MemoryBound . | grep n=; done
```

Receipts: `raw/churn.jsonl` (variant, seed, counts), `raw/diskfull.jsonl`, `raw/memory.txt`,
`raw/qualification.txt`.
