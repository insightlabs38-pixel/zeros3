# MA2302: exact pack-staging allocation bundle
Single rebased patch for DF82/83 commit 0796cc9ed88035b0f0ab2eb330faddd6a65dd936 and engine 649a7525f33c60466fbab33a24e5dac106814c97. Combines the exact standalone changes MA2286 (lazy DEFLATE), MA2291 (ordinal sampling), and MA2293 (drop redundant prepared input). No changes to deciding whether or how to encode, order, byte limits, hashes, or publish. The generated producer source and O/P cache IDs are stamped once for the bundle; old analysis-cache keys may miss once rather than altering pack interpretation.

MA2297 measured the interaction in 54 actual repacks with identical output pack lists and 3,276 exact reads after reopening. Pure small-object repack allocated ~12% less; the two mixed stores allocated 1–2% less with variable timings. Do not add the individual percentages or infer RSS. The staged live heap measurement remains MA2289. This patch does not include sparse COVER, shared or worker-local payload ensembles, wider windows, or the later index-work experiments.

Use this bundle instead of applying the three standalone patches together; the latter overlap generated producer stamps. Test with bash ma2302/run.sh after running the referenced experiment/standalone prerequisites. No original product branch was modified.

Verified engine blob 14e47eba58a903cb0137151931c09418decc8eda: patch reapplies exactly, producer check passed, and so did 12 focused checks (including foreground yielding), eight race checks, three four-worker crash/recovery cases, and Linux amd64/arm64 builds.
