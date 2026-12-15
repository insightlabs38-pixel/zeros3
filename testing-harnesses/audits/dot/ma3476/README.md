# MA3476: stock repeat explains the large timing spread
Same exact curl/CMake signed inputs and complete native plans as
MA3470. Six permutations per Go heap limit place each of the two
identical stock arms and one reuse arm in each position twice.
Readback and plan/cost equality passed. Correctness race coverage is
in MA3470; MA3476 is a normal optimized timing experiment.

- Curl at 96 MiB: reuse used 156 MB vs 267/270 MB cumulative;
  median GC cycles fell from 14 to 8. Reuse won wall and CPU versus
  both stock copies in all six trials. Wall medians 454 vs 476/681 ms.
- Curl at 3 GiB: reuse 157 vs 263/266 MB, 7 vs 12/13 GC cycles,
  ahead of both in 4/6 wall and 5/6 CPU trials (451 vs 719/495 ms).
- CMake still allocated less at both limits; at the 3 GiB limit
  reuse beat both controls only 2/6 for wall and CPU. Do not generalize
  a curl improvement to CMake or all work.
- The two identical stock curl arms differed up to 2.16x wall and
  2.12x process CPU in the same triple. The earlier 2x outliers were
  not evidence of a repeatable algorithmic regression. The run
  does not identify what caused the noise or establish a steady
  throughput gain independent of the test runner.

Hold default selection until MA3481 compares an independent
count-only route. The cumulative allocation reduction is repeatable.
