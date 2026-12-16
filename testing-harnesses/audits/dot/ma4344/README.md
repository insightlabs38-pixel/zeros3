# MA4344: actual CMake keys do not support a general shorter threshold

Pinned CMake paths and file bytes from three lexical prefixes;
signed first and continuation pages exactly match on both plain
and URL path shapes. Recovered 90 ordinary and 18 race cells
without rerunning either completed phase.

The 32- and 64-byte paths make no material allocation difference.
Across the six prefix/encoding panels, faster CPU counts range
1/5 to 4/5 and medians reverse on scope. For example, plain
CXXModulesCompile moved 2.23 → 1.68 ms at 64 bytes (3/5 wins) but
2.72 ms at 32; the mostly-short Modules control's URL run at 64
moved 1.75 → 2.94 ms (1/5). These are local process timings, not
production latency. Hold default thresholds and the plain probe.
