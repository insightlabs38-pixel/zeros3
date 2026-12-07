# F22 barriers: what orders an acknowledged small PUT, and what one barrier could save

Pin DF48 `3ab035dd`. Host: ext4 (data=ordered) on virtio `/dev/vda`, write-back cache. Numbers are
guest block layer (`/proc/diskstats`), never device or NAND amplification. Power loss was not tested:
every crash statement below comes from code reading plus process-kill tests, and a process kill
does not prove power-loss durability.

## Happens-before graph (one group commit of small objects, objects < 1 MiB)

```
body hashed, records built
  -> W1 pwrite records at segment offsets (segWriteAt)        segments/<seq>.seg
  -> B1 fsync(segment)            [barrier 1: records + size/extent metadata durable]
  -> publish records to the in-memory locator (segPublish)
  -> W2 pwrite visibility frame(s) (132 B per small PUT)      journal/visibility.log
  -> B2 fsync(visibility.log)     [barrier 2: visibility durable]
  -> object visible; HTTP 200 sent (ack)
  -> W3 pwrite ack watermark slot (512 B, no fsync: a lazy hint, not a durability point)
seal (background, 32 MiB target): index + footer -> fsync -> verify by re-read -> link into packs/ -> fsync dirs
```

Crash states (process kill, by construction and by the P1C / F22 kill tests):

- before B1 ends: any subset of W1 pages may be on disk; recovery scans the segment, keeps the
  longest valid record prefix, quarantines the torn tail to `tmp/seg-torn-*` and truncates. No frame
  names the records, nothing was acknowledged.
- after B1, before B2 ends: records durable, frame absent or torn; the object is not visible after
  recovery and was not acknowledged. The records are dead bytes until seal/gc.
- after B2, before the response: visible after recovery, never acknowledged (allowed).
- after the response: both barriers completed; the object must survive. 24 kills / 34,544 acknowledged
  objects checked in `TestF22PresizeRealKillDuringSmallPuts` (P1 binary); process kill only.

## Where the bytes and flushes go (1 KiB PUT, one writer)

| Component | Bytes/PUT | Evidence |
|---|---|---|
| Engine, block layer, put + drain | 19,489-19,534 B, 6.41 writes, 2.009 flushes | raw/screen, raw/dev (arm A) |
| Out-of-engine control `cur` (same files, same syscalls, rec 1,450 B, frame 132 B) | 19,503 B, 6.38 writes, 2.00 flushes | raw/barrier/barrier.jsonl |
| Two 4 KiB page writes (segment page + journal page), no metadata change (`prezero`, setup excluded) | 10,357 B | control |
| Filesystem journalling caused by growing two files (`cur` minus `prezero`) | ~9.1 KB | control |
| Process view (`write_bytes`, page-granular, no fs journal) | 9,775 B | raw/dev (agrees with F16-005's 10.2 KB) |

The gap between the process counters and the block layer is ext4 journal commits: one per fsync of
a file whose size or extents changed. Group commit already shares them: 16 writers pay 6.3 KB and
0.49 flushes per PUT.

## Control results (median of reps; bytes/commit = loop + drain; setup = one-time zeroing/allocation charged per commit)

| Mode | What it models | Bytes/commit | + setup | Flushes | p50 ms |
|---|---|---|---|---|---|
| cur | DF48 | 19,503 | 0 | 2 | 0.364 |
| segfa | P1: segment fallocated, fdatasync | 15,669 | 6 | 2 | 0.337 |
| falloc | both files fallocated | 11,866 | 10 | 2 | 0.270 |
| prezero | both files pre-written with zeros | 10,357 | 3,158 | 2 | 0.267 |
| combined | one file for records + frames, one fsync | 9,788 | 0 | 1 | 0.190 |
| prezero-srf | prezero; sync_file_range on segment, fdatasync on journal | 10,047 | 3,158 | 1 | 0.191 |
| combined-prezero | one prezeroed file, one fdatasync | 5,833 | 3,152 | 1 | 0.134 |

At the holdout's mean record size (9,037 B, L3, unseen corpus): `cur` 25,693 B (engine arm A 28,363 B:
ratio 0.906, inside the frozen +-10%), `prezero-srf` 17,648 (+11,130 setup), `combined-prezero` 13,436
(+10,505 setup). H7 PASSES as frozen (setup excluded by the frozen definition). Exploratory reruns at the
same size (`raw/holdout/barrier-l3x-exploratory.jsonl`, after the holdout): `combined` 17,380 B, 1 flush,
p50 0.195 vs 0.394 ms; `segfa` 25,664 B (no saving with uniform 9 KB records, while engine P1 saved 12.9%
on the real size distribution).

## What the control can and cannot be used for

- It reproduces the engine's absolute cost at the mean record size (1 KiB: 19,503 vs 19,489-19,534;
  holdout mean: 0.906 of the engine). It is a mean-size model, not a size-distribution model: its P1
  analogue does not transfer at uniform 9 KB records.
- Whole cost changes the ranking. With zeroing charged, `prezero-srf` costs more than `cur` at 9 KB
  records (28,778 vs 25,693) and `combined-prezero` saves 7%, not 48%. Pre-zeroing pays only if the
  zeros are already on disk (a recycled, previously written file), which no ZeroS3 layout has today.
- The robust one-barrier bound is `combined` (no zeroing): -50% bytes, -50% flushes, -48% p50 at
  1 KiB; -32% bytes, -50% flushes, -50% p50 at the holdout mean size; -10% bytes at 64 KiB records.

## One-barrier designs (DF52 inputs, not implemented, no format changed by F22)

1. Combined WAL. Records and visibility frames in one append-only file, one fsync (or fdatasync on a
   preallocated file) per group. Fence needed: with a single barrier the pages of a group have no order
   among themselves, so a frame may reach disk without the records it commits. Each frame must carry a
   checksum over the records it makes visible, and recovery must reject (not repair) a frame whose
   records fail it. Seal then splits records into a pack; the visibility stream needs its own compaction
   (DF40's sealed journal). Crash states: before the barrier, any subset of the group's pages; after it,
   the whole group. Contract unchanged (ack after the one barrier).
2. Prezero + sync_file_range. Data written into already-allocated, already-written blocks, waited with
   sync_file_range, made durable by the journal's later fdatasync flush. Risky on three counts:
   sync_file_range neither flushes the device cache nor persists metadata, so it is only safe while
   every block is pre-written and its metadata already durable; durability of the records now rests on
   a later flush issued for another file; and records are published to the locator before any flush,
   so every consumer that acknowledges on B1 alone (multipart part uploads, dedup against a published
   record, seal) would acknowledge non-durable data unless it also waits for a flush. It changes what
   B1 means across the engine. Not recommended without an audit of every B1 consumer.
3. P1 (implemented as a candidate patch): keeps both barriers and the format; removes the segment's
   size/extent journalling only. Holdout: -12.9% bytes/PUT at one writer, -5.7% at 16, flushes equal.

## Slow-flush sensitivity (MODEL, not measured on a slow device)

Per-commit latency ~ W + k x F, where k is flushes per commit (2 at DF48, 1 for designs 1-2) and F is
the device flush latency. Measured here: flush time 0.064 ms per flush (`FlushMS`/flushes, write-back
virtio), so flushes are about a third of the 0.36 ms control commit. If F were 1 ms, one-writer PUT
latency would be about 2.3 ms at DF48 and 1.3 ms with one barrier; at F = 8 ms, about 16 ms vs 8 ms, and
one-writer throughput is bounded by 1/(k F). Group commit divides k by the group size (0.49 flushes/PUT at
16 writers), so the benefit shrinks with concurrency. No slow device was emulated (no privileged
dm-delay); F23/F24 can test it.
