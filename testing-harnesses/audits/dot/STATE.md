# ZeroS3 Dot research state

- MA47 ACTIVE, owner `7e061cae71560db31f016820be4c78c8`, lease through 2026-12-05T08:21:52Z.
- Qualified source a87a40f288f58495b4ec8049522ff31cd2fb4d43, contiguous rows 82955–83642. Latest active development 98da6b238ad156884e126b1d090a1a1d1ab8c7c7; previous LR32 close 28ee2311dbb61283db0c385144d2f8c92a8b7a12.
- Next exact small/multi-part authority sketch, native encoded piece assembly, and independent proof buffer/context accounting; no publication outside audit/dot.

- First screen: 32 exact bottom-k cases across true Lua/nginx/Zstd fixture sizes and short-reader boundaries; 11 real writer-aligned legacy pieces, 27 coded pieces. Small 4 KiB sketch composition: 1008 to 248 B/op and 15 to 5 allocations. Large wall timing mixed; repeat held-outs. Actual root proof/write baseline passed incl cancellation and short writer checks. Independent proof buffers and planner order still in work.

- Native retained proof: exact 4 KiB/seven probes, 410,768 →128,144 B/op; separate main-cap and nonshared probe-buffer lanes. Exact legacy/coded copied chunks and writer counters pass. Typed comparator agrees with stable two-pass oracle across 128,910 positions. Repeated CPU screens and original root/real group/race qualification remain.
