# DF13 · Sublinear similarity and economic candidate discovery

## Decision

The native region policy already reaches the observed storage frontier
on most tested histories. The exhaustive reference improved visible jq
allocation by 8,192 B, or 0.54%, and tied the incumbent on UnicodeData
and NASM. The proposed retrieval modes found a useful native
posting-skew operating point on generated data. They did not improve
the independently acquired authentic storage frontier. Keep the
experimental retrieval algorithms in the research harness. The native
engine retains its existing discovery policies and index format.

## Physical confirmation

Numbers are allocated bytes with every registered version visible.
Both independently acquired three-history panels produced identical
results at every measured lifecycle state.

| History | Native region | Native region plus persistent index | Exhaustive native XD | Best new retrieval |
| --- | ---: | ---: | ---: | ---: |
| jq tar and members | 1,511,424 | 1,552,384 | 1,503,232 | 1,519,616 |
| UnicodeData | 356,352 | 372,736 | 356,352 | 356,352 |
| NASM ELF | 778,240 | 794,624 | 778,240 | 778,240 |

The strongest mixed structural and compiled oracle also reached
1,503,232 B on jq, and tied the region baseline on UnicodeData and
NASM. The ordinary mixed jq lane reached 1,662,976 B. The option and
choice logs preserve the difference between candidate discovery and
selection under the physical-cost model. For the initial six
development panels, region and exhaustive XD tied after actual
placement. [Opportunity audit](AUDIT.md)

On jq, region used 20 native encodes in 571–685 ms of planner CPU.
Exhaustive XD used 224 encodes in 8.18–8.39 s. The prototype's
two-base budget used 14 encodes in 311–324 ms, but also used 8,192 B
more than region. At the same candidate budget, native region
retained the full-region allocation with 14 encodes and 635–642 ms.
Its extra matcher preverification and the changed graph both affect
the CPU comparison. A targeted native two-candidate ablation
removed the optional shortlist preverification and kept the same
allocation at 580 ms, with six matcher checks still needed by the
complementary pass. Selective retrieval left actual base-source loads
unchanged at 6,599,373 B on jq, 4,089,066 B on UnicodeData and
3,663,112 B on NASM. In the latter two histories, lower budgets
saved no native encodes and the experimental index increased CPU.

The follow-up authentic cohort used 48 cross-key ripgrep source
names over two independently re-acquired releases. Contextual pairs
and region both reached 200,704 B and used 38 native encodes.
Contextual pairs reduced aggregate query time from 0.96–1.08 to
0.23–0.24 ms. Total planning CPU was 73–74 ms for contextual pairs
and 62–68 ms for region. The economic-residual policy used 72
encodes and 241,664 B. The persistent union used 127 encodes and
237,568 B, including its index. Some snapshot and pruned receipts
varied by one 4 KiB allocation block across the two runs.
[Protocol](COHORT.md) · [Tables](raw/summary.tsv)

## Diagnosed opportunities and limits

In the frozen jq run, 8,192 postings that only named the query object
used up the large tar's posting budget before any eligible candidate
was evaluated. Removing those terms let the trimmed query nominate
the older tar and certify its weighted shortlist. Physical allocation
still reached 1,519,616 B. The corrected query resolved an actual
retrieval failure, while placement and surviving dependency choices
still determined the final outcome.

The 42-object generated posting-skew cohort provides a native positive
control. Region allocated 2,179,072 B with 168 encodes, and the
matched budget-two control still allocated 2,179,072 B with 84
encodes. Contextual or economic-residual retrieval used 84 encodes
and 2,146,304 B. The persistent union reached 2,138,112 B with 329
encodes. The contextual approach sat between these native storage
and construction points. Its survivor allocation exceeded the
region control after expiry. Treat this as a specialized diagnostic,
with no corresponding allocation gain in the independent histories.

In the metadata-only geometric experiment, from 512 to 32,768
documents, the rare-case linear posting count grew from 513 to 32,769.
The proposed exact threshold visited one posting and used two
membership probes at both ends. The B7 posting stage visited 19
entries in both cases and found the planted candidate. Under contextual
skew, the pair lookup found the sole colocated candidate with one
posting while the incumbent single-term shortlist missed it. With
only huge common lists, the bounded method correctly withheld a
certificate. Costs of constructing the paired index, false negatives
on displaced anchors, and lost candidates under a work cap still apply.
This is separate from measured native allocations.
[Algorithm and assumptions](METHOD.md) · [Raw trials](raw/)

## Retention and qualification

An unchanged native region replan after jq snapshot expiry converted
the sole surviving object from a dependent delta to CDC. Actual
allocation fell from 1,511,424 B to 57,344 B for 73,728 B of disk
writes and 58 ms of process CPU. The placed survivor still served
exact signed reads. This measured dependency retirement dwarfs the
8,192 B visible-history discovery gap in the same family.

The primary confirmation checked 3,354 exact signed payload responses,
including 234 per-request cold probes. All targeted payload pages
reported zero residency after eviction. The ripgrep cohort added
480 exact signed payload responses. Focused race tests passed
scope fencing, stale hint handling, refresh, corrupt run handling,
snapshot-only eligibility and native closure transfer. The threshold
fuzzer completed 7,880 cases and the single-file engine built.
The prototype certificate is advisory. Normal proof and read
validation are unchanged.

## Implications for later research

- **DF14** should price index lifetime and refresh alongside cold
  query work. A contextual posting could be worthwhile for sparse
  local motion or skew, where a measured candidate gain can amortize it.
  Plan-time materialization currently persists even when nomination
  budgets shrink.
- **DF15** should retain actual chunk reclaimability and physical
  extent accounting. An option can improve an additive estimate and
  leave allocation unchanged. Select a granularity jointly with
  dependency lifetime.
- **DF16** should measure whether independent record compression
  loses enough context to justify a shared immutable dictionary.
  DF13's reclaimable-CDC proxy does not price storage after such a
  representation change.
- **Candidate and optimizer research** should keep advisory search
  separate from proof, then measure catalog admission, dependency
  retirement and physical placement independently. Small exhaustive
  catalogs are a useful periodic check on where that pipeline loses value.

[Reproduction](REPRODUCE.md) · [Evidence](raw/)
