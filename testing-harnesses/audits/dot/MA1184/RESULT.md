# MA1184: qualify binary root marking for the offload planner

Independent artifact on integrated DF69/70. Offload already observes
the root membership; it now consumes the binary sets after that same
scan instead of materializing the legacy map and building them again.
No change to the observer, eligibility, batch grouping, checksum or
publication. This is separate from tier status and tier move patches.

Exact dry-run reports match the original on two mixed cold stores.
All 12 signed loopback reads and both deep store checks per lane passed
after applied verified offload. The original offload/read/recall/collect
lifecycle and producer identity passed in normal and race. Source
producer keys unchanged; reconstructed zero-fuzz patch exact.
[MA1183](../MA1183/RESULT.md) is the separate allocation measurement.
No external bucket activity or measured production throughput.
