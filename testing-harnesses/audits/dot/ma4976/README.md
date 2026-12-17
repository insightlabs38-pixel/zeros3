# MA4976: avoid unused cohort owner work in online arrival grouping

Standalone DF123/124 owner f6020da0439d4ae0cfb017bd66b943afba88cefd. When the original planner already groups by arrival, retain the nonnil reachability observer but skip its per-root cohort naming/lookups and hash only where the original plan uses a cohort key. Normal offline grouping and disabled-hold behavior are unchanged. No observer removal, placement rule, liveness representation, format, deadline or price change.

The independent signed apply control compares the original selector against this one: 12 member packs, 3 bundles, 945,337 uploaded and verified bytes, identical SHA/offset/size identities, and one live metadata pack kept local. After reopen, each arm matched all 120 current bodies, the deleted object's snapshot body, the completed active part, and deep verification.

MA4970 measured the change separately on actual dry-run planning (512→0 unused lookups; 1.840→1.760 MB normal allocation in capped online hold with identical selected/held/deferred groups). Signed apply above is a correctness holdout, not a throughput claim. Keep the larger nil-observer alternative held: it changes authority root refolding.

Publication requires five ordinary and five race groups, two focused retire-all, both Linux builds, and independently checked forward/reverse files. Do not stack stamps with MA4708's binary liveness patch or another owner.
