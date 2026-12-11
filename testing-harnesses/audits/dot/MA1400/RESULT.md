# MA1400: qualified worker-local file handles for offline repack
 
> Corrected descriptor-only replacement: [MA1412](../MA1412/RESULT.md). Corrected combined alternative: [MA1411](../MA1411/RESULT.md). This historical patch remains on hold.

> **Hold this historical patch.** The guard used for descriptor reuse is also set by online maintenance; it did not enforce the advertised offline-only scope. The memory-only MA1401 is unaffected. See [the scope correction](../indexes/DF71-72-STAGING-SCOPE.md).

Standalone patch for DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`. In ordinary offline compressed staging, each worker uses the existing verified handle reader with at most eight local descriptors. Handles close when the worker finishes or switches locator snapshots. The historical patch bypasses verified-raw handling; it was meant to leave online behavior unchanged but the guard does not enforce this. No codec, format, or liveness-rule changes.

- 17 focused groups normally and with the race detector. Includes exact serial/parallel packs, few/many source files, explicit Linux descriptor checks after repack, blocked and reconstruction tests. Two targeted worker=4 recovery points passed normally and with race; Linux amd64 and arm64 both built.
- Producer keys unchanged; zero-fuzz reconstruction produced tested SHA-256 `664374fdce642a992faa275c0145735d833f59a1b9393415dfb5fd617b2bb458`.
- [MA1398](../MA1398/RESULT.md) measured ~64–66% fewer whole-repack open calls and ~2 MB lower allocation in the tested fixtures. Do not generalize elapsed time or claim an online/S3 performance change.

Apply in a disposable exact-base worktree; copy the supplied test file into the module root and use the scoped selections in the runner, normally and with race.
