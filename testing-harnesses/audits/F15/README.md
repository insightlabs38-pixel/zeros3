# F15: fundamental compression and redundancy frontier

**Verdict: LIMITED.** Source pin e8e86c5 (DF27 close); audit branch `audit/df-f7-f14`, this directory only.
No writes to research/next or main. Root test suite NOT RUN (targeted suites only; see patches/README.md).

## What the bytes say
The engine's largest avoidable loss on related objects is the cold codec's *context*: which bytes prime each
restartable 64 KiB LZRC block, and how many. It is not the lack of a collection-wide phrase graph, and for
versions the existing delta lanes already beat every context method tried (DECISIONS.md, `raw/headroom.tsv`).

- **Patch candidate (no format change)**, `patches/F15-cover-cold-dict.patch`: the 32 KiB cold dictionary is
  selected by COVER over the pack's own records, admitted only when it pays for its two stored copies.
  Dev -1,290,690 B over 16 stores; frozen holdout -1,397,303 B (-2.57%; jsonB -14.6%/-21.8%, can-json -12%);
  binB +0.06%/+0.09% (inside the frozen limit, F15-002). Base binary reads and deep-verifies patched stores.
- **Patch candidate (reader only)**, `patches/F15-dict-window-pool.patch`: LZRC blocks decode into pooled
  windows that already hold the dictionary instead of copying it per block (F15-012).
- **Strongest research result**: a larger pack-scope dictionary (in sample, written with the pack) keeps
  every block independently readable and closes much of the gap to solid coding: frozen holdout at 1 MiB,
  -3.9% to -47.6% (one copy), -1.7% to -43.6% (two copies). Engine prototype capped at 256 KiB by the record
  limit (`patches/F15-X-big-native-dict.patch`, format change): a further -3,477,046 B over 22 dev+holdout
  stores, none grows, all verify, delete/prune/gc/repack lifecycle test passes. Its extra decode CPU
  (+8% to +65%) disappears with the window pool (`raw/decode_timing_pool.txt`).
- **Refuted**: a persistent collection library trained out of sample (frozen holdout, all 3 collections);
  whole records as an in-place library. **Held**: solid groups (6-86x read amplification), PPM coder (estimate).
- **Outside the payload**: in a small-object store, manifests and the visibility journal are ~1.4 MB of
  npmA's 5.1 MB and compress 3-4x (F15-005); single-block records carry 64 B of redundant digests (F15-006).

No CRITICAL or HIGH finding. New frontier opened: pack-scope context sizing and its record format (F16).

## Files
| file | content |
|---|---|
| DECISIONS.md | headroom table, decomposition, decision table, ranked architectures, port sketch, F16-F18 handoffs |
| FINDINGS.tsv / .jsonl | F15-001 ... F15-012 with evidence paths |
| IDEAS.md | ideas ledger F15-I001 ... F15-I019 |
| RECONCILIATION.md, HOLDOUT.md | prior-work reconciliation; holdout freeze written before any holdout byte was read |
| METHOD.md, REPRODUCE.md | panel, contracts and charging; commands to rebuild every number |
| patches/ | three patches with README (tests, evidence, missing gates) |
| code/, raw/ | harnesses and scripts; receipts (absolute bytes) |

## Why LIMITED
Root suite not run; the 1 MiB dictionary exists as a research codec, not in the engine format; metadata
coding is measured, not prototyped; the PPM result is an estimate; timing comes from a shared 4-vCPU host.
