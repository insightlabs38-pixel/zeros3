# LR46: reuse exact numeric entropy setup
**Verdict: PARTIAL.** Keep the format-preserving decoder work. Do not
propose the shared-bank/refinement wire format from these results.

DF39 already encodes arithmetic and XOR model residuals with conditioned
lengths. We read [nine complete primary sources](SOURCES.md) and tested only
their new transferable components: reuse of codebooks, reuse of checked
decoder setup, and conditioning the first two bits after the leading one.

## Actual emitted payloads

Five pinned public checkpoints, six tensor classes per model, separate fit and
withheld tensor rows. Pythia-14M is actual F16 (steps 1000/2000/4000);
SmolLM2-135M is actual BF16 (base → instruct, withheld rows of the same pair).
Every lane keeps the same base. Controls include a wider checkpoint gap,
misaligned reference, and random targets. The exact local oracle tests all
four native NRC context configurations on each of three lossless residuals,
standalone FPE, DEFLATE and raw. We charge the extra selector, bank headers,
bank identity and common 20 B/window checksum/extent allowance. These are
encoded bytes plus explicit framing, **not** physical pack bytes or an
end-to-end archive result.

| Cohort | 4 KiB | 16 KiB | 64 KiB |
|---|---:|---:|---:|
| SmolLM2 base → instruct, best tested admitted policy | −14,851 B (1.95%) | −8,090 B (1.10%) | −8,801 B (1.20%) |
| Pythia near, best tested admitted policy | −2,386 B (0.37%) | −682 B (0.11%) | −552 B (0.09%) |
| Pythia far, best tested admitted policy | 0 | 0 | 0 |

The frontier is post-measurement over finite candidate policies, not a
trained gate or generalization claim. Sparse shared lengths alone on Smol
are −9,933 B (1.31%) at 4 KiB and only a 93 B net global win at 16 KiB;
no net win at 64 KiB. Refinement keeps a small gain at larger sizes, but
the compact replay was still 1.41–2.35× slower than warm stock in the four
paired 4/16 KiB cases. Its 96 binary frequencies require only 192 resident
bytes, so a big table is not what makes that tradeoff unattractive.

## Reuse without a format change

* Prepared existing native headers cut 4 KiB replay from 29,232 to 4,176 B/op
  (7 to 2 allocations). A bounded exact-prefix cache repeats that advantage
  when access is local: capacity four served 1,020/1,024 hot-four reads from
  ~66 KiB of checked headers and native tables; capacity sixteen served
  1,008/1,024 hot-sixteen reads using ~263 KiB. A sweep of 64 distinct headers
  hit zero, and 16-entry shifted/sweep residency peaked near 312 KiB. A
  no-hit cache adds work; no sign-off for unconditional caching.
* The cache keys full checked frequency-header prefixes and the native mode,
  not a hash. The per-frame exponent base stays independent. A hit reuses
  only immutable tables; decoder state and extent remain frame-local.
  This is a hook for a later authenticated store/cache evaluation, **not**
  a claim of a cache win below the existing decoded-window cache.
* `patches/direct-native-flat.patch` independently fuses checked table
  expansion into native packed words. It does not add a cache, new wire,
  metadata, or stock encoder change. It preserves unused zero-frequency
  contexts and the existing parse/refusal rules. In four paired CPU lanes,
  traffic fell by 8,480 B and three allocations per call. Timing improved
  for three cases, but not for SmolLM2 4 KiB; allocate less, not uniformly
  faster.

[Reproduction](REPRO.md) · [Costed portfolio](raw/portfolio.tsv) ·
[Benchmark medians and spread](raw/medians.tsv) · [Follow-up](NEXT.md)
