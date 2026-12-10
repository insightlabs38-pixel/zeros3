# MA1094: qualified bounded Brotli output and raw span

[Clean patch](bounded-brotli-output.patch) includes only the two trace allocation winners from MA1091. It pre-sizes only ordinary declared output blocks, after existing table and output-bound checks, and appends aligned raw spans only where complete bytes already exist. Incomplete-span handling, trace, producer and overlap COPY paths stay unchanged. Staged source equals zero-fuzz reconstruction.

Brotli, Brotli-Q6 and LZ4 control passed signed whole/range replay after reclaim, pack and reopen, and deep verification. Stock parallel replay and both scoped race tests passed. [MA1091](../MA1091/RESULT.md) measures about 53% less allocation only in warmed direct tracing. [MA1087](../MA1087/RESULT.md) does not establish the same improvement in complete Analyze or migration. No format change or product integration.
