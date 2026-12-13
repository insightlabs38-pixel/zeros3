# MA2718: Whole-command verification qualification is mixed

Compare the sealed MA2705 baseline and MA2717's three bookkeeping changes
with the same local warmed store, interleaved AB/BA, seven pairs per
case and worker count. All 84 timed runs report exactly the same JSON
within each fixture, including no damage. CPU below is child process time.
This suite intentionally does not label subprocess RSS as a memory win:
the recorded maxima were the same in both arms.

| Fixture | Workers | Paired elapsed ratio | Paired CPU ratio | Faster elapsed pairs |
|---|---:|---:|---:|---:|
| 1,012 real CMake members | 1 | 1.102 | 1.093 | 0/7 |
| 1,012 real CMake members | 4 | 0.989 | 0.977 | 4/7 |
| Two curl tars, each with an alias | 1 | 0.977 | 0.988 | 6/7 |
| Two curl tars, each with an alias | 4 | 1.009 | 1.004 | 2/7 |
| 512 controlled unique objects | 1 | 1.193 | 1.189 | 1/7 |
| 512 controlled unique objects | 4 | 0.907 | 0.935 | 5/7 |

The independent reader-only experiment already gave mixed serial timings;
these larger serial cases confirm the first bundle is not a blanket
upgrade. Keep the patch and correctness results, but do not promote
the bundle unchanged. Next isolate the planners, serial fast path and
parallel ring in the same whole-command fixture. Elapsed and CPU are
local-on-cloud results, not cold I/O or serving-tail claims.
