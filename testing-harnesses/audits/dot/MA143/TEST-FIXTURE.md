# Existing DF35 fixture race reproduced

Enabling the race detector on TestDF35SmallContextFallsBackWithoutMembers exposed an unsynchronized call counter inside the test's synthetic read callback. Concurrent staging exercised it on both the MA142 baseline and the MA143 candidate; the reported accesses are in zeros3_df35_test.go, not production handle state. Both original logs are retained. Ordinary test runs happened to pass.

The separate optional test-only diff changes this counter to an atomic ordinal. The pricing reads still succeed before the threshold and later short members still fail, so the same rollback invariant is exercised under concurrency. The production engine patch does not include this test fixture edit. Rerun focused native and race cases with the corrected disposable test before publishing a preferred MA143 variant.
