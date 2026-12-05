# MA39 reproduction

On Linux with Go 1.27.0, Python 3, gzip, Zstd CLI 1.5.7 and several GB of scratch, run:

```bash
bash /path/to/MA39/code/run.sh /path/to/zeros3-git-repository /scratch/ma39-empty
python3 /path/to/MA39/code/summarize.py /scratch/ma39-empty/raw /scratch/ma39-results
```

The runner verifies closed DF38 source and both original release archive digests, creates deterministic Zstd test frames, applies each candidate to an independent root, verifies original bytes/receipts, and alternates stock/experimental order. All measurements use 3 Go threads. Table cases tagged `off` are fixed-size 8 KiB single-block match overlaps against preallocated output, not archive throughput.

From the same scratch root, `MA39_FIXTURES=/scratch/ma39-empty/fixtures bash /path/to/MA39/code/confirm-zcopy.sh` runs a separate four-fixed-iterations-per-family CPU confirmation (user+system CPU with GNU time). Do not run it concurrently with other builds or measurements. Replay controls and native parser benchmarks do not claim clean cold-device latency.

For separately qualified composition use a clean detached worktree of DF38. Set `MA39_FIXTURES` as above, then run `bash /path/to/MA39/code/integration.sh /scratch/zeros3-ma39`. It only changes the scratch worktree, verifies the Lua version holdout before generating its Zstd envelope, and exercises exact gzip/Zstd reads, race, and standalone build. S3 signed checks are a local loopback correctness proof, not performance receipts.
