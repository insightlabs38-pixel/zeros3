# MA1265: compose the guarded planner with one-pass pack upload

**Outcome: exact composition qualified.** This contains the MA1258
offload planner, including MA1248's sparse metadata guard and earlier
grouped binary observer, plus MA1257's single-pack proof/buffer reuse.
It does not include any admission or foreground-priority changes,
idle pools, ReaderAt upload bodies, multipart overlap or format change.

Pinned integrated DF69/70 `08fcb4bc81baa544ca6de6cd497847a66afe47a3`.
The standalone and MA1258 add-on apply at zero fuzz and reconstruct
`2191b89d5deeb8626109538af7efbe992121f78913956eefde46650b10f1f5e5`.
Producer keys are unchanged. Eight primary focused groups pass normally and
under race, including threshold bounds, cohort hashes, applied 108-pack
bundle plans, single/bundled/multipart offload and recall, DF22/23 and
deep Verify. The two new live fixture groups include 18 exact signed
reads per test mode. Both Linux builds pass.

This is composition qualification, not an additive time or footprint
claim. Apply one standalone patch or its corresponding add-on, never
both. The [additional real persisted-locator holdout](raw/guard-holdout.log)
also passed normally and [under race](raw/guard-holdout-race.log) on the
same exact combined source, adding 12 exact signed ranges per mode
across sparse-selection and dense-fallback arms without rerunning the
other eight groups.
