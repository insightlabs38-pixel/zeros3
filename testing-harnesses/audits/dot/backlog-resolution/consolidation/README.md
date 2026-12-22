# Running audit consolidation on DF135 (28 accepted units; partial combined qualification)

The single rolling backlog-campaign replay targets exact owner revision `6a8f18084021014b79f5b379c56c77554baa746e`, engine blob `09f279f0e8ef237400e423185b922abaf96ff9e2`. Its prior [27-unit checkpoint](https://github.com/insightlabs38-pixel/zeros3/tree/8cb88fa65d0d4214900b8fd9d46d163b5a8f4852/testing-harnesses/audits/dot/backlog-resolution/consolidation) contains the exact DF135 overlap reconciliation and 82 ordinary/82 outer-retire passes. Those results are not asserted for this changed engine.

Unit046 adds bounded raw-pack sample routing with exact independent position/native-estimate and impacted owner integration tests, 12 ordinary/12 outer-retire passes and 20 additional mixed-screen repeats independently. Its adaptive sparse alternative remains held. Unit047 is trace-only and excluded. The original unit patches, negative studies, and earlier evidence are retained.

`consolidation.patch` applies byte-for-byte to the exact owner, including regenerated producer identity. Independent clean `git apply --check`, apply and compare succeeded across 25 changed/new Go files. Engine `6702f4e7fbdafb60766c527c40717f6f9fc6cdc5`, patch SHA256 `a5c2a6e74c7978e568c921b53f712f8633e5d45393bcf17907693ccd7df2c690`. Go 1.27.0 linux/amd64. Rebuilt producer identity passed.

Focused incremental ordinary lane: 19/19 pass. Outer-retire first attempt: 18/19 pass, `TestDF72ScreenMixtures/1` failed because its borderline mixture was admitted. Independently the unchanged 27-unit baseline reproduced the same failed test and exact sampled bytes/written bytes in one of 30 repeats. A separate 20-repeat candidate run passed 19 and reproduced one failure. No test or gate was altered. Both candidate failures and the baseline failure remain in the receipts; this is a partial combined qualification, not a clean full gate.

The owner DF135 had failed fast and authority gates followed by focused fixes, not a successful full rerun. No claim beyond the named exact configurations and no writes to owner, main, research/next or Duet refs. Continue the backlog with the remaining measurement questions.
