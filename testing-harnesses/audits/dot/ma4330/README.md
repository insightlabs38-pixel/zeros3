# MA4330: portable XML word probes exact, not yet worthwhile

All 458,752 two-byte lane tests matched existing XML character
admission. Arbitrary-input window/reference comparisons and real
signed first/continuation pages were byte-identical; existing
signed URL and escaping suites pass normal/race (60/10 cells).

Plain long ASCII process-CPU median 2.115 → 2.075 ms, 4/6
wins. Escape-heavy plain XML 3.257 → 3.857 ms, 1/6, with
no material allocation change. The short and mixed samples do not
establish a win; URL control retains the old path. Hold this
unconditional candidate. MA4346 measures avoiding repeated probes
on the same escape span, and MA4344 uses genuine mid-width keys.
