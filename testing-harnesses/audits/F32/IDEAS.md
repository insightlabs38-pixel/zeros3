# F32 ideas beyond this audit's scope

1. **Tensor identity across checkpoint containers.** The held-out model family holds the same weights as safetensors
   and as a PyTorch `.bin` (zip of pickled storages). Solid xz reaches 46.9 MB; ZeroS3 strong 50.8 MB, default 51.3 MB.
   The kind-8 representation parses safetensors only, so the `.bin` copy pairs by byte delta. A tensor-hash pool keyed
   by dtype/shape/bytes (ZipLLM's TensorDedup) that both containers reference would need a pickle/zip storage parser and
   a shared component contract, a new representation rather than a fix, hence beyond F32.
2. **Replay predictor cost.** On strong gzip reads the predictor's window search (`repIRwindow.search`) is 52% of CPU
   (dev d-tgz profile) and replay runs near 7 MB/s. Explicit headers cut units, not the per-unit search. A bounded
   search memo per unit, or recorded match hints for units that are re-read, could lower both read and optimize CPU;
   it changes the replay program format, so it needs its own DF with compatibility fencing.
3. **Plan cache as stored state.** The plan cache is 0.4-1.5 MB per held-out family and 15.9 MB for Go ELF strong (2.1x
   its 7.4 MB store). Whether to keep it, compress it or rebuild it on demand is an economics question (optimize CPU
   72 s per pass on Go ELF vs bytes held) that needs lifecycle measurements over many passes, which this audit did not run.
4. **SQLite page-aligned versions.** Solid xz is 2x smaller than ZeroS3 on the SQLite family (0.32 vs 0.65 MB) where
   only byte deltas apply. F29's extent-local update lead fits here; a page-diff representation keyed by page number
   (B-tree pages move little between versions) would be the test.
