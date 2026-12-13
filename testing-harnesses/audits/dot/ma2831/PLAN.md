# MA2831: qualify the empty-swap guard as an independent patch

The MA2829 stock lane reproduced loss of clean locator-generation
eligibility after an empty/cancelled physical retirement. The diagnostic
candidate kept that eligibility with identical signed and deep read
results. Qualify only the no-op guard, leaving the separate pack-search
work out. Re-run both empty/cancelled cases plus existing true retirement,
concurrent maintenance and old-reader checks, race, producer stamp,
and Linux amd64/arm64 builds. This is an invariant fix, not a statement
about how often online maintenance sees an empty retirement.
