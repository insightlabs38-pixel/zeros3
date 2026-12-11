# LR446: try to reverse the sparse-cache result with wide reads

LR444 says sparse persistent residency wins short signed access once
placement reads and uploads are charged. That says little about complete
replays. On publicly pinned nginx and zlib release archives, same native
format and same 2 MiB local cap, test 25%, 75% and whole signed reads
across reopened phases. Compare stock persistent pages versus explicit
fit-checked recall, separately charging recall/proof and demand reads,
with real allocated disk bytes. One-shot/first phase and four repeated
phases are separate totals. No phase policy/default, no WAN or device
latency claims. This tests a different read geometry, not an attempted
reproduction of MOST's multi-device throughput.
