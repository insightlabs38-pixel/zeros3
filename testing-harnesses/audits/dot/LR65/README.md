# LR65: compact immutable replay-cache programs

**PROMISING, not an engine default.** A shared frame-relative residual index plus packed operation coordinates clears the preregistered resident-byte and warm-range screen on three independent stock histories. Cache pressure and admission CPU do not yet justify deployment. No engine, native wire, error semantics, read-range geometry, or default changed.

### Five independent processes on CPU 8

The flat-packed mode uses the cheapest frame-relative list, bitmap or runs with a dense fallback plus narrower source and (where legal) output coordinates. Tiled-packed substitutes 128-byte residual tiles with sparse offset/value pairs or dense vectors. Both replay the same original operations against the raw basis. Heterogeneous controls include real CLR DLLs, jq ELF releases, Terser releases and the exact ELF text of two independently built native engine revisions. Four CLR histories also exercise LR64's write-time assist, without altering the raw read basis.

| Stock pair | Dense → flat-packed charged bytes | Change | Warm mixed p95 | Compile cost |
|---|---:|---:|---:|---:|
| Newtonsoft.Json | 622,964 → 472,916 | −24.1% | 23.35 → 20.27 µs | 341 → 1,159 µs |
| Collections.Immutable major | 238,100 → 188,932 | −20.7% | 35.23 → 30.39 µs | 90 → 365 µs |
| ZeroS3 native ELF text | 2,934,066 → 1,935,136 | −34.0% | 12.04 → 10.86 µs | 2,504 → 8,564 µs |
| System.Text.Json major | 620,748 → 514,073 | −17.2% | 14.88 → 16.00 µs | 162 → 781 µs |
| jq | 1,736,672 → 1,644,664 | −5.3% | 26.64 → 17.35 µs | 1,042 → 985 µs |
| Terser | 11,884 → 10,556 | −11.2% | 1.71 → 1.55 µs | 13 → 9 µs |

Relative time is the ratio of median process p95s, not a confidence interval or end-to-end result. Fixed order, shared host and raw-memory I/O limit latency claims. Tiled-packed saves 29.1% on stock Newtonsoft and 25.5% on Immutable major at ~1.02–1.03× p95, but is 1.18× on native ELF and 1.24× on Immutable's small update. Per-op sparse metadata frequently consumed the savings; narrowing only coordinates could not recover most dense residual bytes. Four LR64-assisted histories saved 32.0–47.8% flat-packed, but compiles there cost 7–10× dense.

The 24k-request two-hit model at equal 4 MiB charges gave 18,441→20,489 hits and 5,206→3,114 evictions. At 16 MiB both had 23,510 hits and zero evictions although flat-packed resident charge fell from 7,811,977 to 5,727,901 B. This is modeled capacity, not a production hit-rate or RSS result. Paid compiles and admission misses need a real served, pressured workload before adoption.

### Proof and reuse

- 70,800 synthetic output comparisons. On 12 genuine histories, all 13 modes checked whole output and 448 mixed ranges (69,888 range comparisons per repeat), and matched raw basis read count, total and ordered range digests. Full native envelopes validated against target and raw basis SHA. Eight injected read failures per relevant comparison preserved error and exactly corrected prefix; the first experimental wrapper did not, and its receipt is retained.
- Scoped race run passed the synthetic matrix, partial failures and all genuine histories. Go vet was clean.
- Re-downloaded all four official inputs and independently rebuilt both Go ELF sections; all six extracted inputs reproduced their pinned SHA-256.
- See [full-text transfers](PAPERS.md), [reproduction](REPRODUCE.md), [all retained charges/timing ranges](raw/combined.tsv), and five individual runs in `raw/v4/`.
- Preserve V4 as test-only code. A future fixed-budget service study should separate extra compile allocations/CPU, live admission and true hit rate; guard by hotness and residual share rather than compacting every admission.
