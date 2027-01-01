# Exact deterministic encoder work-frontier attribution
DF251 instrumented test-only source on Go 1.27.5. Native reference exit 0, 90.09 s. Stock and instrumented coded bytes/decoded bytes exact for two repeated work-count traces of actual source, installed Go ELF, and frozen PyPI JSON; gzip fallback raw exact (zero parse boundaries). Counts/maxima repeat exactly; elapsed windows do not.

| Input 4 MiB | Parse boundaries | Chain probes | Logical prefix bytes (match+rep) | Largest per-boundary rep relaxation |
|---|---:|---:|---:|---:|
| Source | 3,857,849 | 67,484,349 | 77,093,799 | 272 |
| ELF | 3,888,962 | 65,330,010 | 75,925,513 | 1,088 |
| PyPI JSON | 3,166,331 | 53,785,486 | 81,952,407 | 232 |

Source's 261.484ms largest elapsed 64-boundary window had 1,154 probes, while repeatable largest-probe window (1,216) was 0.040/0.038ms. Largest elapsed window changed substantially between repeats. ELF similarly showed elapsed 96.415ms at 893 probes versus 1,216 probes 0.139ms. This establishes wall vs counted work are not interchangeable on this shared host; counts are not cycles or actual memory traffic, and OS scheduling is a possible explanation, not measured proof. No native park policy or accepted patch. Next meaningful discriminator is per-thread CPU vs wall on pinned single-thread run with separate load calibration, only if cooperative scheduling remains a real issue.
