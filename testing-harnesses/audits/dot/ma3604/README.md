# MA3604: bounded output for large version listings
Exact text and JSON bytes for nil/current/deleted/escaped
controls, including error propagation. All timed output
lengths and SHA-256 hashes match. Seven figures below
describe formatting/receiver measurements, not history
decode or total process RSS. The hash sink retains no body.

65,536 entries, two repeated stock medians:
- JSON cumulative allocation 164.69 / 246.68 MB -> 15.80 MB.
  Heap observed at output writes 115.96 -> 73.84 MB, from
  starts 53.90 / 58.04 MB. These are samples, not true peaks.
- Text cumulative allocation 38.72 / 38.72 MB -> 7.03 MB.
  Heap observed at output writes 41.21 -> 23.76 MB, from
  starts 16.73 / 16.74 MB.
At 8,192 both formats also save substantially. Large text
elapsed wins all pairs; JSON elapsed mixed. Tiny lists pay
buffer setup, so MA3614 limits the candidate to >=4,096
historical rows and checks real persisted CLI output.
