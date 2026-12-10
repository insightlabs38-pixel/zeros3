# Executable audit handoff
All publication is audit-only. No change to `research/next`, `main`, or Duet. Current audited engine: integrated DF65/DF66 at `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`.

| Item | Portable outcome |
| --- | --- |
| [MA992](MA992/RESULT.md) split canonical writes | Avoid full-image append; ~22–23% less allocation in the independent construction screen. |
| [MA994](MA994/RESULT.md) single validated unit lookup | ~23–24% less fresh small-range allocation on ELF, ~12–13% less on PE; warm essentially unchanged. |
| [MA998](MA998/RESULT.md) streaming restart offsets | 14.5–17% less construction allocation relative to the already split writer. |
| [MA1002](MA1002/RESULT.md) three-change patch | Integrated combination with 104 signed byte-exact ranges, matching old roots and both standalone builds. |
| [MA1004](MA1004/RESULT.md) symbol parser | Independent standalone patch. Isolated ~half the allocation, complete build ~3–4% lower. |

Use MA1002 for the first three rather than stacking their old source stamps. MA1004 is separately qualified; if combining, regenerate the producer identity and rerun the scoped signed/format checks. No percentage is additive or a measured whole-suite throughput gain.

[MA997](MA997/RESULT.md) and [MA999](MA999/RESULT.md) preserve exact optional compact-cache experiments; no policy promotion. [The roster storage trial](LR-EXE-COLUMNS/RESULT.md) saved 11–12% on the roster but under 0.4% of whole bytes in its CDC/DEFLATE proxy; no new format. The long legacy optimizer/reclaim test timed out under race guard; native direct/cache exactness and scoped producer/format checks passed separately.

[MA1010](MA1010/RESULT.md) is an independently qualified compact alternative to the MA994 reader on the same pristine pin. It leaves the original cache charge unchanged and includes MA994's shared hunk. Four clean stock tools selected it and passed 144 signed native ranges. No combined MA1002+MA1010 patch or timing claim.
