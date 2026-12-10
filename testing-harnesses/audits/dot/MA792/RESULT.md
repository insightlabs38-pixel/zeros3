# MA792 — Stock-seal LZ4 shadow: workload-dependent, not a format patch

Both native arms verify the actual stock sealed descriptor, segments, SHA/index and last-frame boundary. The test arm obtains exact immutable payloads from a read-only LZ4 fixture sidecar, verifies each existing decoded CRC, and executes the same complete checkpoint-free native replay. All live and archived namespace state matched.

| Fixture | Extra modeled sealed bytes vs existing DEFLATE | Warm reopen CPU vs DEFLATE |
|---|---:|---:|
| Compact insert | +8.6% | 0.834 |
| Compact overwrite history | +8.9% | 0.736 |
| JSON history | +67.3% | 0.650 |

The compact overwrite tradeoff looks interesting, but compact inserts missed the predeclared 20% CPU target and JSON's size premium is large. Do not propose a blanket codec switch. The sidecar reused exact stock block boundaries but was not a stand-alone seal format: normal outer verification still read the stock file, not an LZ4 segment. Physical packaging, recovery compatibility and performance on cold devices remain untested.