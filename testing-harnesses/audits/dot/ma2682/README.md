# MA2682: verified replay and sparse projection add-on

Apply `df89-df90-replay-and-sparse-projection-addon.patch` to the sealed
MA2676 engine `54f01f573f2c01c3208f668510d04d474c40e26a` with zero fuzz.
Result: `f49307ea8eff969b10a2042093dfc12e7f6a265d`. Read-only DF89/DF90
owner engine: `fdb3c553890488ad1c9da2f38c94a96513e60944`.

The add-on includes exact sparse projection banks, occupancy-based selection,
sparse-only reply sizing, and bounded import proof repair-buffer reuse.
MA2681 used binaries built from the pre-projection owner parent and the
independent dense MA2676 engine. Neither peer has the new sparse code.
The modern side passed the actual older fallback and the separate dense
peer's 20 initial writes, zero unchanged writes, and two writes for edits.

The source map and producer source stamp were regenerated; producer closure
sums are unchanged. The checks are focused, not a full suite. There is no new
wire/persistent format, default rollout or extra performance claim. MA2683
and later manifest/export experiments are not part of this combination.

`bash ma2682/run-exact.sh` uses the predecessor engine/test staging from
MA2667, MA2676, MA2679, MA2680 and MA2681. Raw receipts separately record
12 focused checks, seven race checks, and Linux amd64 and arm64 builds.
