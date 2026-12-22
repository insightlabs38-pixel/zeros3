# Running audit consolidation on DF135 (30 accepted units)

The rolling backlog-campaign replay targets exact owner `6a8f18084021014b79f5b379c56c77554baa746e`, engine `09f279f0e8ef237400e423185b922abaf96ff9e2`. Prior exact [rolling29](https://github.com/insightlabs38-pixel/zeros3/tree/316375c7b32706b4eb10c7d949f7fca0a27bb72c/testing-harnesses/audits/dot/backlog-resolution/consolidation) retained the DF80 random-window failure, [rolling28](https://github.com/insightlabs38-pixel/zeros3/tree/bd66238143b86a3aac696728fd41137ac49d7588/testing-harnesses/audits/dot/backlog-resolution/consolidation) retained the borderline raw mixed-screen failure independently reproduced on rolling27, and rolling27 had 82/82 named cases per mode. These are historical exact configurations, not assertions about every test on the changed engine.

Unit050 corrects the existing deterministic DF80 random-window baseline by expiring stale unconfirmed streams after a turn through the existing stream table. Native trigger trace, randomized model panel and matched native panel are supplied; broader coverage heuristic held. The correction does not change confirmed readahead policy, demand semantics or validation. No original assertion modified.

Independent clean apply/check, apply and byte-compare succeeded across 27 changed/new Go files, including regenerated producer identity. Engine `a46720319e530fa01271ce0fa23259f8f03093d3`; patch SHA256 `bff66a7746a97b3b714e6980b4ce5b01829f7dd746e609eb1dccdf2260d62b75`. Go 1.27.0 linux/amd64. Rebuilt producer identity passed.

Focused incremental combined lanes: 20/20 ordinary and 20/20 outer-retire passed, no skips, including the formerly failing full DF80 random/continuous/readahead fixture, new stale and four-interleaved-read cases, previous cold-admission promotion tests, deep verification and remote lifecycle tests. Prior raw mixed-screen assertion remains recorded and was not part of this incremental lane. Owner DF135's full gates were not cleanly rerun, and no full or cross-platform gate is claimed.

All independently accepted improvements and held experiments remain preserved. No writes to owner, main, research/next or Duet refs.
