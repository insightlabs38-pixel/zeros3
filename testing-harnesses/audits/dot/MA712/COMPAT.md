# MA712 rollout scope

Closed DF61's [documented upgrade contract](https://github.com/insightlabs38-pixel/zeros3/blob/c4525522e59d7de5ab7f4be8dc58f009ffb0bf51/docs/OPERATIONS.md#L346-L368) says to stop the existing server cleanly before installing the new binary. The overlapping old/new stage-writer counterexample is outside that documented sequence. It should not block a normal stop-then-upgrade, but it rules out inferring a supported rolling upgrade or attributing immediately reusable space to a live unleased legacy descriptor. No product policy change proposed.
