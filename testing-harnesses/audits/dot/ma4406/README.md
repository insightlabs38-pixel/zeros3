# MA4406: clean age-bounds candidate on DF117/118
Same remote-clean selections as stock on actual young/mixed/old bundle
fixture and binary live-byte census. For the partially live targeted
bundle, newer timestamps rejected it and old timestamps accepted it.
Exact signed reads after reopen, normal and race, one reusable producer
stamp, two Linux builds and byte-exact inverse. The candidate has no test
hooks or instrumentation. MA4402 independently measured stat reductions;
MA4406's stock counter is not an instrumented count for the clean code.
No reclaim, billing, or full-cleaner performance claim; MA4418 tests an
actual carry independently.
