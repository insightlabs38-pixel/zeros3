# MA1381: qualified bounded LIST response-buffer reuse

Standalone patch for DF71/DF72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`. Wide LIST responses with an estimate from 64 to 256 KiB may reuse a buffer from two nonblocking slots. Idle retention is bounded to 512 KiB per process; this is not a cap on in-flight response memory. Short and over-ceiling estimated responses still allocate normally. If a request outgrows its borrowed buffer, the larger allocation isn't put back. XML is still checked and completed before setting headers, and the buffer is returned only after the writer finishes.

- 14 focused groups, including ordinary, escaped/oversized, short and concurrent signed continuation controls, the two-slot bound, standard LIST coverage and producer identity. Normally and under the race detector.
- Both Linux builds passed. Zero-fuzz reconstruction reproduced tested SHA-256 `969ac0b1fd462b50e1a662f6b09f6b3c59da6cb79fa9c29797b8a4118165dc64`; no producer-key changes.
- MA1379 separately measured 55–64% less allocation per timed signed response across wide and mixed 1/4/16-client lanes when this reuse strategy was added to the MA1375 read baseline. No storage or wire-format changes. This batch is compatibility qualification, not a claim of identical speedup on every LIST shape.

Apply the patch to a disposable exact-base worktree with `patch --batch --fuzz=0 -p1`. Copy the test file to that module's root and run the selection in `run.sh` normally and with `-race`. The generation script is provenance, not a prerequisite for applying the qualified patch.
