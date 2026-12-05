# MA66: Exact region discovery with a smaller posting index

**Verdict: EFFECTIVE for posting memory and construction allocation.** DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`, region-sampling through shortlist verification, lines 95,448–96,224. Native plans, cache hit counts and DF32 authority records stayed exact. This is a transient planning index, not a smaller authority or feature-cache format.

| Native regional index | Stock retained | Grouped retained | Build allocation, stock → composed |
|---|---:|---:|---:|
| DF32 | 412,504 B | 265,536 B | 966,848 → 600,368 B |
| Text wide | 3,708,408 B | 1,901,392 B | 8,478,912 → 5,095,728 B |
| Ladder wide | 4,848,832 B | 2,678,956 B | 11,124,928 → 6,620,304 B |
| Binary wide, held out | 4,164,944 B | 2,047,908 B | 9,535,680 → 5,530,144 B |

- **Grouped postings and direct scatter.** Equal hashes share a key and offsets, while all exact node IDs and their ordering survive. Resize the prefix directory from distinct keys. On mostly unique grouped-release captures the adaptive gate stays off; the retained layout is unchanged. A bounded 512-row temporary avoids most per-bucket allocations on skewed inputs, while a disordered bucket beyond that capacity still matches stock. Independently, 48-bit packed suffixes saved some memory but were substantially slower on related synthetic lookups. Do not substitute them for adaptive grouping.
- **Physical retained heap confirms the table, not room RSS.** After GC, text was 3.72 → 1.92 MB per index, ladder 4.85 → 2.69 MB and grouped-release ~0.712 MB on both. A separate single-part skip-copy scan was exactly byte-equivalent but retained 10.4% more feature heap at ~96 KiB and 22.2% more on one 1 MiB related input. The independent extract patch keeps the final copy and avoids that retained-memory penalty.
- **Ranking alternatives checked.** The heap improved broad synthetic top-k cases but its threshold never activated on four measured native decks (at most five rare candidates on any ranked content). Shorter posting range vectors reduced isolated allocation but were not a clear speedup. Bounded chunk ranges and constant share-weight popcounts preserve integer rounding and exact cache keys. Uniform shares occurred on 419/480 text, 534/640 ladder and 540/560 binary targets; every native target in these decks needed at most eight chunk boundaries.

## Same-binary preseeded warm workloads

| Fixture | Index construction ratio | Later whole CPU ratio | Later whole elapsed ratio |
|---|---:|---:|---:|
| text-wide | 0.83 | 1.05 (0.79–1.50) | 1.05 |
| ladder-wide | 0.64 | 1.04 (0.79–1.16) | 1.04 |
| binary-wide | 0.76 | 1.08 (1.00–1.35) | 1.08 |

Five matched process pairs per fixture, with the initial call reported separately in the receipts. Construction consistently benefited, but this did not become a whole-warm speedup. The compact layout is an exact memory tradeoff, not a recommendation to enable it everywhere.

**Independent cold paths.** The copy-preserving rolling/inline candidate passed exact real extraction, plan and record checks, with no physical feature-heap penalty. Its cold extraction paired medians were 1.09× text and 0.98× ladder, despite clear wins on smaller isolated inputs. The combined region bundle reached 0.98× and 1.01× cold whole-plan medians on those lanes. Keep the extraction and weighting changes independent. The feature-major shortlist experiment also matched native results; captured ranking elapsed was mixed, so it is preserved separately rather than replacing the stock ordering path.

Qualified with ordinary and oversized-disordered posting checks, full hash-window/threshold oracles, exact rank and warm-reuse matrices, DF32’s 20 applied changes plus reopen and whole/ranged read checks, scope-appropriate race/vet/build and exact Git patch replay. No full root suite or live deployment.

[Method](METHOD.md) · [Reproduction](REPRODUCE.md) · [Posting patch](patches/scatter-groups-bounded.patch) · [Extraction patch](patches/inline-copy-roll.patch) · [Next](NEXT.md)
