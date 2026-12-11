# MA1270: combined read-index build and compact decode

**Outcome: exact standalone and MA1226 add-on candidates.** Compose
MA1226 raw/blocked sidecar construction with MA1224 compact immutable
parsed rows. Sidecar wire, stored block bytes, lookup validation,
residency charge and admission are unchanged. Keep this portfolio
separate from the planner and upload in MA1265.

Pinned DF69/70 `08fcb4bc81baa544ca6de6cd497847a66afe47a3`.
Both forms apply without fuzz and reconstruct source `7ca6c97d0fab982b0b434a24c46bf9dc9f185db9ecd5abc58e557974a1b60ac7`
and the adapted DF23 logical-row test. Producer keys did not change.
Eight normal and race groups pass, including both signed fixtures,
raw/DEFLATE/LZRC and parse controls, ordinary DF22 offload/recall,
and producer identity. Both no-CGO Linux architectures build.

The initial compile was fixture-only: the older test expected direct
materialized rows and needed its stock builder function in the test
package. The repaired receipt uses the already verified logical
row accessor and exact stock builder. No storage-format change or
additive allocation/throughput claim.
