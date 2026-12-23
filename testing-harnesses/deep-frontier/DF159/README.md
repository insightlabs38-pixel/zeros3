# DF159: what protection of small packs costs, and joined packs

Baseline research/next 16ab8f1f (DF152-DF155, engine 3a9ca639). Integrator of DF156-DF159 (integration and gates: last sections). KB = 10^3 allocated bytes.
Host: 4 vCPU, ext4, Go 1.27.5. **Outcome: in a store with sets beside it, small packs that rest are joined without being stored anew: 24-35% less space where small packs
dominate, about 2% where they do not. Domains can be declared to fail in groups. One store feature, `packjoin1`, written only by such a join.**

## Where the parity goes
A set beside the store takes min(size, 1 MiB) for a pack below 8 MiB and an eighth from there on; that is the least any code needs to repair a 1 MiB run in every pack. DF152 gives each
family of related content a pack of its own, so a store of seven collections had 13 packs of 26 KiB to 4.3 MiB and sets of **65%** (single collections 68-110%).

| for those 13 packs (code/model.py, a model) | sets KiB | one 1008 KiB run on the device repaired | two runs |
|---|---|---|---|
| a set per pack (DF141) | 7636 | 1.00 | 0.75 |
| a second copy of each | 11780 | - | - |
| one set over a cohort of packs that stay apart | 1536 | **0.83** | 0.05 |
| **the packs joined, one set** | 1528 | 1.00 | 0.08 |

A cohort breaks the promise already for one run (it hits several files that share rows), and a retired member is an erasure in the others' set. Not built. Merging the ordinary way
gives the families one reference and loses what separate ones save (DF152: +58%).

## What was built (zeros3.go: maintJoin, section 4b4, section 16j)
1. **Joined pack.** Stored records are copied byte for byte; each part keeps its own reference, and a relative record belongs to the last reference before it. Each record is decoded and
   proven while it is copied; publication, the final reread and retirement are the ordinary ones. A source that does not decode is left where it is.
2. **When.** Last thing of a quiet pass, by DF155's rent: what separate sets cost more than a joint one, times the age of the packs, must equal two days of the bytes rewritten. The group is the run of packs
   in size order that frees most. Without `PROTECT.json`, or with columns in domains (where length hardly matters), nothing is joined.
3. **Failure groups.** `-domain hostA=/mnt/a`: columns are spread over the groups, `init` refuses a layout one group can break, `status` states the promise in groups (checked against every
   placement and loss in TestDF159Tolerates), and a sync moves columns written before the declaration. Undeclared domains are now reported as not known to be independent.

## Results
Byte-days per day of store and sets, pin to new (raw/dev.txt, raw/holdout1.txt)

| | small packs | large packs | KB | pack bytes written |
|---|---|---|---|---|
| development: 7 collections, releases 3 / 10 days apart | all | - | 21190 to 16057 (**-24%**) / 19208 to 14686 (-24%) | +20% / +74% |
| same, last two releases kept | | | 3437 to 3361 (-2%) | +29% |
| held out: 7 collections, 3 / 10 days apart | 7% | 93% | 27793 to 27354 (**-1.6%**) / 25674 to 25190 (-1.9%) | +6% / +80% |
| same, last two releases kept | | | 4982 to 4424 (-11%) | +44% |
| held out, cffi wheels alone | all | - | 6306 to 4989 (-21%) | +102% |
| no sets; columns in 2+1 domains | | | level (0.1%) | level |

- **The held-out target (15% on the mixed store) was missed.** One collection there is 17 of 23 MB and already sits in packs of 4-7 MB. The gain follows the share of packs below about 3 MB and is
  nothing the rule can choose. The others alone: -4% to 0%, but cffi (below) and katex-fonts, whose +3.9% came from one rewrite a day earlier or later in both arms (6 repeats each; nothing joined).
- Maintenance CPU on the held-out mix: +1%, 10 days apart +24%, two kept +39%: a joined pack that a new release touches is split into families and coded again.
- Reads (cold caches, one core): p50 level; 4 KiB p99 0.31 to 0.40 ms, 1 MiB p99 0.75 to 0.81 ms (the reference tables of all parts are read first).

## Limits
- The promise is per pack and unchanged, but a joined pack is one pack: **two separate runs that used to fall into two sets may fall into one** (0.75 to 0.08 in the model; the same as for any pack
  of its length before). Documented in OPERATIONS. In the model, joined packs
  with `-m 4` repair both runs in every trial for 26%, less than separate sets with `-m 2` (65%, 0.75); `-m 3` does so in 0.37.
- Joined packs end at 32 MiB of content, so that they can still take part in a family's rewrite. Later releases repeat less against them: pack bytes +7% on the development mix.
- Groups are the operator's word. All domains here were directories of one disk: mechanism, not availability. Prices are DF155's (CPU and storage list prices), with no term for flash wear.
- Tried without effect: requiring every member, not the average, to have rested; copying a family that leaves a joined pack whole instead of coding it again (one family in two runs).

