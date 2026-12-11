# MA1270: qualify the separate read-index build and decode portfolio

Combine MA1226's raw and compressed sidecar construction with MA1224's
compact immutable parsed rows. Preserve byte-identical sidecar wire,
source producer/checksum identity, exact signed reads and incumbent
cache accounting. Keep this independent from the MA1265 planner/upload
port. Carry the already qualified logical-row DF23 test adaptation,
then verify both production and test source reconstruction, normal/race
and both Linux builds. No throughput or additive heap claim.
