# MA2170: Use typed piece IDs when modeling kept pin and delta records

Kept pin and delta records already hold typed digests, so the incumbent planner can feed those identities directly to its component model. Keep the existing representation walk, per-component pricing, deduplication, option ordering and read-layout construction. Do not include the separate transient memo or array-sizing experiments.

[MA2161](../ma2161/) found 34–42% lower allocation in filled wide keeper graphs. [MA2165](../ma2165/) tested real complete plans: unchanged choices, state and pricing, with only 1–3% total allocation saving on wide plans and essentially none on narrow ones. Keep this as a local cleanup, not a claim that the whole planner is materially faster.

Apply independently to pinned DF81 4074ce8 to produce engine b0f019f923dde235e36a995a6778c38213adf735. The change is outside MA2160 and does not alter product defaults.

Twelve focus, ten race, 144 exact proof/layout rows, 54 exact signed replays, both Linux builds and fresh patch application passed. Focus includes the existing rep-group planner, raw-storage pricing and plan cache/revert tests.
