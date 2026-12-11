# MA1602: multipart ETag scratch and post-proof reference reservation

Base `6a060cad098a2347326645d02fff33bf072a0d93`;
engine blob `e3eadf8b8ed222f4d2b3266d65b42f0be0ab11c5`.
[Apply this patch](multipart-scratch-df7374.patch) to that base.

Reuse one 16-byte decode buffer per ETag and reserve reference
capacity for the already-opted-in zero-read path only **after**
all existing part proofs, size and presence checks pass. ETag
formula, proof acceptance and fallback route unchanged. Capacity
reservation is capped; larger lists still grow as needed.

[MA1600](../MA1600/RESULT.md) isolated one fewer allocation per
part and about 40% fewer allocated bytes for the confirmed
zero-read completion in its quieter pair. Ordinary full-body
reassembly was unchanged. The clean candidate was checked after
upload/reopen with 12 signed parts for each of the ordinary and
proven modes and three exact signed ranges per mode, plus the
existing frontier round trip. Three normal/two race tests,
zero-fuzz reconstruction, unchanged producer checksum table,
and amd64/arm64 builds. No new mode, format or default.
