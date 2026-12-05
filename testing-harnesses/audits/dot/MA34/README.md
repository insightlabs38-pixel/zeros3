# MA34 | Archive restart-state reuse
**Verdict: EFFECTIVE for heap allocation.** [slot.patch](patches/slot.patch) restores exact predictor and escape priors inside each already-owned restart window. Qualify again at adoption; no engine or format change was applied to the development branches. Scope: DF37 `d168103a`, `zeros3.go` 65828–67872.

| Native independent encode, four paired runs | Allocated B/op before → after | CPU change |
|---|---:|---:|
| GNU diffutils, 1 KiB restart target | 145,714,128 → 73,277,200 (−49.7%) | −0.3%, 2/4 faster |
| GNU diffutils, 16 KiB target | 88,103,344 → 69,292,456 (−21.4%) | −0.5%, 4/4 faster |
| Libarchive, 16 KiB target | 20,388,384 → 15,184,408 (−25.5%) | −6.0%, 4/4 faster |

Diffutils exact native replay used 112.88→94.07 MB/op with paired CPU −8.5% (2/3); the short replay tape is descriptive. On development Lua at 1 KiB and nginx at 16 KiB, allocation fell about 67% and 43%. An isolated state operation went from ~5,391 B/op to ~8 B/op once pooled. The window struct grows 5,152 B, but stock and slot both allocated **401,408 B per fresh window** on this Go/Linux host; that is an allocator-class observation, not an RSS guarantee.

- Eight native development binaries matched all 15 canonical code and wire receipts, including stored/dynamic headers, different restart widths and one vs three workers. Both authentic original holdout gzip assets matched stock across the three compared arms in full compressed input, independently inflated bytes, stored units, recipe and seek offsets. No reduction in encoded storage bytes is claimed.
- **Kept separate:** the corrected unit-prefix no-copy path saved additional heap bytes but the combined holdout slowed default-width diffutils by 6.7% CPU. The original prepend attempt lost the unit discriminator during finish and failed ordinary decode; only the corrected standalone patch is kept. The explicitly owned header primitive eliminated 4,912 transient bytes/call batch with −37.6% CPU (3/3), but its native allocation contribution was tiny, so it is not in the slot patch.
- **Not advanced:** lookup-only made no stable native impact. Earlier link load matched all 132 rank/charge receipts and was promising on nginx, but did not have independent timing confirmation. The first wider combined arm slowed Lua short-unit CPU ~20.5% and is not recommended.

[Method](METHOD.md) · [Source disposition](AUDIT.md) · [Qualification](QUALIFICATION.md) · [Reproduction](REPRODUCE.md).
