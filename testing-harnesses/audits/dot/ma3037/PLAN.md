# MA3037 · Conditional typed manifest reader and delta-base verifier

Combine the already qualified bounded reader/planner with the
existing fully validated binary-row decoder for incoming and
base manifests. Preserve every checksum, identity, length,
bound and error precedence. Select incoming scratch reuse only
if MA3036's exact repeat-import holdout improves full-import
allocation at least 2% beyond the typed-only arm in both
corpora, with no >5% CPU or allocation regression versus typed
on either full/delta case. Otherwise seal typed-only, subject
to the typed-only arm itself not showing >10% CPU regression
against stock while A/A stays at or below 1.05×. Safe fallback
to existing JSON parser. Normal/race restore & staging, exact
reapply, unchanged producer closure, both architecture builds.
