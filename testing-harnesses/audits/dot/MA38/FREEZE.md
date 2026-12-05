# MA38: manifest materialization on DF38

LR27 shows that existing binary manifests save allocated blocks on the native tiny-object path. MA8 (older baseline) already proved a direct binary projection in a parser microbench. First qualify that exact patch lineage on DF38, not a reimplementation. Pin source at 7a97e801e273c9a56317590a25b14cfd5549bb70 and checksum 0baac9c6d1665ca1a690fb91d1b38388056b1d02fa3b53912c107e1f93a2b3e9.

Candidate A: apply archived MA8 binary.patch after verifying context. Existing scan checks, raw row digest, field/cumulative lengths, digest-checked caller and caching unchanged. Measure native load on already-written tiny and release-archive objects and raw parse width 1, 16, 1024, 16384; warm cache, JSON and large manifests are explicit controls. Qualify on LR27 signed retention (including snapshot-only root) and standard binary golden/mixed-format tests, race, stdlib standalone. Check persisted bytes and patch scope; do not recommend default simply from integration success.

Candidate B, independent: compact common canonical JSON temporary allocation. First check zero/one-row heap sizing and splice, no parser/acceptance change. Preserve full Decode fallback, fail-closed invariants, signed metadata, sorted rows, cache budget. Compare empty, tiny, moderate and long manifests with two real fixture layouts.

Candidate C, independent: inspect binary writer temporary header/time staging and metadata-driven growth. Pick only exact byte-preserving change; no format surgery. Profile simple and metadata-heavy, measure allocation vs throughput; no keep if only warm parse artifact or hidden cost.

Run lanes one at a time from separately built binaries, five paired native cached/cold repetitions followed by selected integration tests. Measure native authenticated cache miss separately from client-signed correctness; do not misrepresent warmup as disk-cold. Reuse earlier MA8 artifacts and list new tests explicitly in report.

Candidate D (added during source read, before D qualification): segment plus exceptionally large encoded manifest currently encodes and hashes twice, once before the segment flush and again on the loose fallback. Reuse the same immutable bytes and digest only after the original flush succeeds; preserve manifest pin, directory sync and maintain touch order. Compare below and above the 64 KiB manifest threshold in both serializers, using only local Store API for metadata beyond ordinary HTTP header budgets. Existing pack/RSS limitations apply.
