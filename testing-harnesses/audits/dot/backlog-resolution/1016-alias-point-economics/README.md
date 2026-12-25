# F41 exact independently verified point alias materialization
1015 measured whole-group replay as an intentionally conservative reference. This successor uses actual persisted sidecar offset index, complete group SHA and structural row validation but reconstructs only the requested exact base manifest, validates destination SHA and decoded UUID, and compares output to independently reloaded native original. Three same-store balanced arms: direct original native manifest raw read, sidecar cold group, sidecar one-group memo of already verified immutable raw bytes. Uniform deterministic and clustered locality traces, 128 requests per trial, group1/16/64/256, actual two forks and source/destination edits/reopen. Actual file bytes and group read counters, no provider/device throughput claim; candidate does extra parsed-manifest proof relative to direct raw read, explicit scope. No production alias format or lifecycle change.

## Result
# 1016 — verified single-target alias lookup economics

Actual rebuilt two forks, source snapshot and destination identities were verified again after independent native source/destination mutations and reopen. Every persisted group fully verified during setup and all point requests used exact offset index. New point parser checks complete group digest and row boundaries then reconstructs only selected source manifest, validates destination SHA and native decoded UUID, compares to independent original native manifest; it does not have expected output bytes in the decoder. Three arms rotated across six observations (two forks, three repeats), 128 actual point requests each, uniform index and clustered 32-adjacent-row geometry. Direct native raw read is the lower-scope baseline; candidate additionally decodes the destination manifest.

| Group rows | Trace | Native median wall | Cold sidecar median wall | One-group verified memo median wall | Cold bytes / memo bytes |
|---:|---|---:|---:|---:|---:|
|1|random|1.13 ms|2.52 ms|2.67 ms|12,687 / 12,687|
|1|cluster|0.54 ms|2.72 ms|2.45 ms|12,687 / 12,687|
|16|random|0.53 ms|6.04 ms|6.34 ms|148,481 / 148,481|
|16|cluster|0.50 ms|7.08 ms|1.32 ms|148,226 / 12,741|
|64|random|0.62 ms|12.92 ms|12.87 ms|553,557 / 553,557|
|64|cluster|0.40 ms|9.86 ms|1.04 ms|553,635 / 25,939|
|256|random|0.65 ms|37.01 ms|19.92 ms|2,147,097 / 1,169,735|
|256|cluster|0.48 ms|33.90 ms|1.89 ms|2,085,616 / 65,176|

Clustered memo hits 117/122/124 of128 at group16/64/256. Native direct remains faster in every observed comparison by ~2.2x–30x; compact sidecar group64 cold random entails >50x target raw manifest logical bytes. Compared with 1015 whole-group verification, single-target decode removes substantial unnecessary source reads, but does not make uniform random access competitive. Smaller groups or direct materialized manifests preferable for random hot keys; group16 and group64 plausible metadata-storage/cold-clone choices with clustered reuse. Actual source snapshot increment, overlay and reverse identity index, lifetime/reclamation and all root categories still need accounting. This is not a live alias format or default, not device or remote I/O. No native patch.
