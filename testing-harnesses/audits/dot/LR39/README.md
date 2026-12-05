# LR39: Bounded exact moves for shared components

**Verdict: NEGATIVE_WITH_EVIDENCE for native promotion; useful restricted prototype.** Eight full primary PDFs (213 pages) informed a separate exact closure solver and native candidate bridge. It recovered the MA60 stress saving under the transition cap, but on four native graphs the full stock global optimizer always selected a smaller plan. No stock-global incumbent improved after either closure pass. Engine/defaults unchanged.

| Fixture | Current bytes | Closure from current | Stock local | Stock global |
|---|---:|---:|---:|---:|
| DF32 | 1,636,273 | 1,042,419 | 774,028 | 746,774 |
| text-wide | 14,417,240 | 8,558,297 | 6,235,141 | 5,745,705 |
| ladder-wide | 19,127,067 | 11,007,790 | 9,082,413 | 8,052,925 |
| group-true | 5,490,605 | 4,903,119 | 4,964,721 | 4,802,646 |

These are matched modeled retained component+record bytes, in a pure-byte policy on the same generated graph. They are not allocated-directory sizes, a claim about default policy quality, or equal time budgets.

- **Hard-cap rescue:** MA60's measured strict greedy at 32,768 transitions stayed at 1,048,576 bytes in the 32-holder/64-alternate fixture. Unrestricted stock needed 67,616 transitions to reach 384 bytes. The restricted deck picked one alternate per holder after 2,080 option visits, used 519 closure incidence/arc scans and reached the same 384 modeled bytes with 32 applied transitions; a forced price rejection cost 64 including complete rollback. A cap below 64 is refused because rollback capacity is reserved. This is not a claim that solving all possible alternates is equivalent.
- **Exact in scope:** 697 generated objectives matched exhaustive enumeration, including 266 requiring sign switching; 203 inconsistent cases produced no answer. A separate 256-case test checked lexicographic minimum switch counts, including 135 ties. Safe handling of signed modeling, capacities and a hard-cardinality counterexample is included.
- **Native geometry:** identical-base candidates yielded zero variables for DF32/text/ladder. A frozen-anchor CDC pin term recovered real candidate applicability; the model checked 290 native partition decks by exhaustive evaluator comparison across the four fixtures, including 24 applied DF32 records across two clones. Whole/range bytes, deep verification and reopen passed. Signed switching did not improve eligibility on the native panel.
- **Incumbents and rejection:** direct anchors attempted 500 transitions total across the four stock-global incumbents. All were rolled back for feasibility, none for wrong occupancy prices. Restricting new anchors' transitive base ancestry to immutable selections reduced those transitions to 30 and rejections from 209 to 14, still with no retained improvement. This is a useful gate, not a complete feasibility solver.
- **Compact cut representation:** 32-bit arc indices and exact capacity reservation reduced the dense 2,048-variable case from 38.0 to 6.94 MB allocated per solve (four-pair median time ratio 0.43). Sparse 2,048 fell 4.87 to 1.24 MB, but had no robust speed gain. The 32-holder solve was slightly slower at the paired median. Keep code and isolated evidence, not a new planner default.

[Model, work units and limits](METHOD.md) · [sources and transfer](SOURCES.md) · [reproduce](REPRODUCE.md) · [full native comparisons](raw/native-full.txt)
