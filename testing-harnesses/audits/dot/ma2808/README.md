# MA2808: exact-owner dense-pack staging, including native publication

Independent candidate uses a slab only at 8,192 rows or more,
with no experiment switch. Exact owner and identical owner
placebo, six rotated comparisons per shape and pack format.
Small 1,024-row control, 8,192 genuinely compressed release rows,
and 65,536 original source-derived tiny raw rows. All 108
build/publish/reopen/deep-verify cases retained the same pack
body identity and whole-file digest as their controls.
All 1,296 signed reads matched original bytes.

- Dense pack construction (body through final sync) allocated
  3.35 MB less in each format, about 36.5%, six of six.
  CPU 0.828× for V1 and 0.740× for V2, five wins each;
  identical-owner placebo was 1.038× / 0.969×.
- Actual compressed release packs saved about 369 KB (18.7%)
  per build in all pairs. Timing there was near placebo.
- Short packs were not changed. Publication-only timing varied
  across identical controls; not a publication throughput claim.

This changes temporary memory and dense construction work, not
pack sizes. Preserve as a standalone patch after generated source
stamping, focused regressions/race, and both Linux builds.
