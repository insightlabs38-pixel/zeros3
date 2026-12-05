# LR23 | Exact search in the archive predictor
**Verdict: NEGATIVE_WITH_EVIDENCE for a general native change.** Six primary full studies and five exact alternatives yielded a narrow GNU grep win in one profile but no candidate passed the frozen two-family rule. Exact tested patches and associated code are preserved; defaults are unchanged.

| Held-out CPU change vs DF37 stock | GNU grep p0 | GNU grep p7 | GNU tar p0 | GNU tar p7 |
|---|---:|---:|---:|---:|
| Hoist query word via helper, paired median | −6.1%, 5/5 faster | +3.5%, 1/5 faster | −1.7%, 3/5 faster | −1.7%, 3/5 faster |
| Inline the first word comparison | +5.4%, 2/5 faster | +7.4%, 2/5 faster | −0.3%, 3/5 faster | −0.5%, 3/5 faster |

- Across three paired profile-0 replay observations each, helper CPU was +1.7% grep / −5.9% tar; inline was +3.6% / −4.7%. Allocation was effectively unchanged. Do not generalize the small replay tape or the useful grep p0 cell to all operation modes.
- Lua/nginx development rejected frontier-byte hoisting and an exact overlap cache. Nginx cache was +4.1% profile 0 and +6.5% profile 7, both slower in every pair. Exact `prefix-frontier.patch` is a separate mixed control. Retained code is not an adoption recommendation.
- The follow-up native trace explained the limited upside: **87–92%** of counted authentic chain candidates hit the existing cheap frontier rejection before an exact extension. Of the actual extension calls, **63–75%** resolved before eight bytes. The bounded same-distance cache could answer 21–27% of extensions exactly, but **56–70% of those hits** were shorter than eight bytes too. Counts exclude out-of-window/stale terminal links and are not time percentages.
- All 144 development rank/charge/budget and native identity lines matched stock across all six binaries. On independent original GNU releases, all four identity lines per arm matched, including original compressed wire, independently inflated plaintext, stored units, skeleton and seek index. Experimental Go compiled. No engine writes on the development branches, no storage format change, no signed performance claim.

The next promising target is the common **rejected link traversal**, not an ever faster long-match comparison. Measure dependent reads and try co-locating prev-link and exact prefix/frontier material, without skipping ordinals or changing their work charge. Large approximate indexes and recent whole-text factorization methods solve a different problem at a different scale.

[Method](METHOD.md) · [Six full primary sources](SOURCES.md) · [Early controls](SCREEN.md) · [Frozen holdout](HOLDOUT.md) · [Reproduction](REPRODUCE.md).
