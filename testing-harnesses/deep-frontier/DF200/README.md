# DF200: old generations of volumes and file trees in the remote tier, read back in a few round trips

Contributor slot 1 to DF203, which integrates and runs the gates. Pin research/next 6bd62120 (DF196-DF199, engine 70e64a20). Engine f40b3227. MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5; the remote is an in-process loopback server behind a delay and a shared rate. DF22, 23, 117, 118, 140, 148, 150, 164-167, 170, 182, 185, F57's
prices and the current source were used; "Atlas" is in no branch; perf-book was not consulted. **No format, store feature, flag, route or command is new.**

## Cost map of the pin
- **Old generations could not leave.** All generations of a volume or tree (and so of checkpoints, image stores and build caches) are `current` to the tier policy: they stay hot for good, or one
  rule sends the newest away with them. Old versions of objects have a scope of their own, `history`.
- **What did leave came back one piece at a time.** Restoring one of 8 Django releases, 4.6 MB stored, from a remote 20 ms away took 227-378 GETs and 5 s; the first mark after a start 163 GETs, 1.3 s.
- Compared, not taken: metadata of packs in their stubs and paged lists (online, no cold pack was held back by one; the disk cache holds nodes after one read).

## What was built (zeros3.go 13f, 13g, 16z, 16za)
1. **Generations have an age.** Under `~volumes` the newest one is `current`, older ones `history`, the UUID is the key for a rule's prefix. The full scan and the live graph give the same tier for
   every chunk; a commit reads only the nodes that its predecessor alone still reaches.
2. **It takes a rule**: `tier policy set -scope history -bucket '~volumes' -tier cold`. Without one nothing moves that did not before. A rule for all of `history` now covers old generations too.
3. **Maps stay near**, as manifests do: listings, marks and `verify` of offloaded generations need no remote, and work without one.
4. **Whole reads are planned** (DF164's planner): maps a level at a time, then file and block contents in windows ahead of the reader. For export, tar, digest, archives, transfers, marks and `verify`.

## Held out (code/HOLDOUT.md, fixed before the fetch; sympy, botocore, pandas: 8, 8 and 4 releases, each as tree and as ext4 volume)
**Reads**, everything remote in both engines, medians over sets and generations, two rounds, every byte compared (raw/reads.md):

| pin to new | 20 ms, 1 Gbit/s | GETs | 80 ms, 100 Mbit/s |
|---|---|---|---|
| tree as tar | 9.0 to **0.52 s** (0.07) | 435 to 30 | 34 to **1.5 s** (0.05) |
| tree exported | 3.8 to **0.57 s** (0.14) | 436 to 31 | 13.8 to **1.6 s** (0.11) |
| volume digest | 2.05 to 1.17 s (0.57) | 108 to 30 | 6.1 to 2.2 s (0.36) |
| volume exported | 1.69 to 1.32 s (0.77) | 59 to 31 | 3.9 to 2.4 s (0.64) |
| first mark after a start: tree, volume | 0.17, 0.12 | 66 to 16, 40 to 14 | 0.17, 0.11 |
| 20 random files or blocks | 1.00 | same | 1.00 |

The pin against itself: 1.00 for all of these. CPU of tree restores 0.41-0.49, of volumes 0.90-0.99; peak RSS 0.91-1.07. Stores that are local: medians 0.91-1.06, the pin's own 0.95-1.05.

**Placement**, the life of each set with maintenance twice a day (raw/placement.md): local bytes at the end **0.28-0.57** of the pin's, byte-days 0.38-0.66. The newest generation then takes at most 1 GET.

**It is not free, hence the rule.** Generations kept apart do not share their coding: local and remote together are 1.27-1.55 of the pin's bytes, maintenance writes 1.18-1.55 as much and takes 1.4-1.7 of the CPU
(LZRC). Modelled cost a month, new / pin (code/econ.py; prices as F57 noted them 2026-12-24, S3's not checked, local prices assumed):

| | S3 standard | R2 standard | R2 infrequent | Glacier instant |
|---|---|---|---|---|
| local at $0.08 a GB (cloud SSD) | 0.58-0.85 | 0.52-0.80 | 0.43-0.71 | 0.38-0.67 |
| local at $0.015 (a disk of one's own) | **1.69-2.07** | 1.45-1.78 | 1.08-1.32 | 0.86-1.22 |

It pays once the remote costs under 0.44-0.69 of the local price per GB.

**Expectations.** Met: 1, 3, 6; random reads of 4; of 5 local bytes and the newest generations. **Missed:** 2, volume exports take 0.58-0.60 of the GETs (bound 0.5; the digest 0.28-0.30); 4, tree exports fetch 1.11
times the bytes (1.1); 5, writes and CPU (bounds 1.3 and 1.4). `pass +16` on volumes took 1.4-1.5 times the CPU (1.5 ms a mark); corrected afterwards, 1.12 in the last run.

**Changed after the plan was fixed:** before any result was seen, maps were made to stay near; after them, the built-in policy became a rule (the prices above) and the marks' CPU was corrected. The final engine was run again:
one round of reads and all six lives, same results (last tables of both files).

## Limits
- One host, loopback, no provider, TLS or loss. No production trace: releases of packages stand in for generations.
- Random reads from a mount or device, and single files, still cost a round trip each. Small files up to 2 KiB lie in a tree's map, so they stay near.
- Page caches of 1 MiB and less gain little (tested: exact, GETs 0.87-1.05). Maps of more than 262144 leaves are not planned.
- The first move to the remote codes everything again at about 2 MB/s per core.
- Tests: raw/tests.txt. Planted defects: raw/defects.txt, 12 of 13 caught; the other only fetches what a reader that left no longer needs.

## For DF203
- **Interfaces:** `volRootRefs.old/tierRoot`, `volWalk(&volWalker{...}, roots, visit)` (new first argument), `volCount.hw`, `volParsed.split`, `eachNode`, `newMapAhead`, `remoteFeed`, `VolumeReader.planned`,
  `FileTreeReader.planned/feed/feedWalk`. A new reader of whole roots should go through `planned`; a new kind of typed root needs only its key in `captureVolumes`.
- `FileTreeFileReader` got fields: build it with names. `rootObserver` hears `~volumes` once per scope and UUID, with nodes apart from content.
- No section number or feature taken. Regenerate the source map, `rgProducerSource`/`rgProducerSums`; costs of the 5 new tests are in raw/tests.txt.
