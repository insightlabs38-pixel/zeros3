# MA4868: qualified selective cold pages on the catalog path
One clean producer stamp on pristine DF123/124. A list scan may reuse
an immutable decoded page only after reading that page again and
checking its SHA. Probe for eight early repeats within 128 checks, then
admit to a bounded, scan-local cache or stop probing. Nothing is reused
across requests. Verified warm catalog hits and legacy descriptors do
not create a cold page cache; point summaries and other walks are
unchanged.

Ten ordinary and ten race groups passed, including exact signed cold
and warm bodies, existing page/graph/root memo checks, explicit first
and last probe states, and refusal of changed current bytes despite a
cached parse. Three focused retire-all tests and both Linux builds
passed; exact forward and inverse reconstruction verified.

[MA4862](../ma4862/RESULT.md) supplies separate evidence of gains on
mixed catalogs and the deliberate late-sharing tradeoff. Nominal held
bytes are not measured RSS. This patch touches plumbing used by MA4846
and MA4858: never stack independently stamped forwards. MA4874 checks a
single-stamp warm+cold catalog composition. No upstream merge.
