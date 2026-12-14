# MA3203 · Four checked DF95/96 changes in one patch

Exact owner `e2a62797`, engine `f116e8fe`; stamped combined engine
`5e32b5b030a3f3e705ae8ca5339acf29c2f8b05a`. Use the combined patch and the one-line snapshot-index
fuzz companion instead of stacking the four generated stamps.

1. MA3186 compact UUIDs and guarded anchor-relative snapshot keys.
2. MA3187 exact portable identity without a disposable frame copy
   when the caller does not return a portable frame.
3. MA3192 bounded paged-only sharing after full fresh reproof.
4. MA3195 plan-cache reader reuse with exact frame/decoder checks.

The integrated signed fixture proved the combination explicitly:
a non-portable first open validated the same exact frame and pages,
did not materialize portable bytes, and a later token shared compact
key and UUID arrays only after the exact page reproof. All 29,126
CMake ranks and 19 signed cases, 48 guarded concurrent-share reads,
14 legacy/paged portable checks and 288 concurrent decoder replies
per lane matched, plus existing lifecycle and cache checks.

21 top-level checks per normal and race lane (including owner fuzz
seeds), both Linux builds, and exact forward/inverse for engine and
fuzz companion. No packed-cache research changes, storage format,
recency/admission rule or owner branch change. The performance and
allocation claims belong to the individual preregistered studies.
