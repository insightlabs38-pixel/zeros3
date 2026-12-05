# LR27 reproduction

Tools: Linux, Go 1.27.0, 3 Go threads, Python 3 and curl. Use a fresh scratch checkout of DF38 `7a97e801e273c9a56317590a25b14cfd5549bb70`, not the historical root of this audit branch. The runner verifies its exact `zeros3.go` SHA-256. No root files are modified: the runner creates a Go test overlay. Public fixture release archives are individually checked before opening; members are only streamed into memory, never extracted or executed. Avoid tmpfs to make block allocation comparable.

```bash
export GOMAXPROCS=3
COUNT=3 bash /path/to/LR27/code/run.sh /scratch/lr27-run
python3 /path/to/LR27/code/summarize.py /scratch/lr27-run/results.log /scratch/lr27-csv
LR27_HIGH_REPACK=1 FILTER='^TestLR27TinyObjects$/^(zstd-1.5.7|shared|unique)$/^(seg-json|seg-mbin|j2-both)$' bash /path/to/LR27/code/run.sh /scratch/lr27-run
```

First results: log matrix includes all 4 phases and physical categories, per-record codecs and four-/16-record groups (raw CSVs preserve all three observations, ordered as in log). Keep separate run dirs if preserving live output logs. Timings are illustrative: not alternated/shuffled, running signed and history tests changes caches, and UUID/timestamp lengths differ slightly. Allocation uses regular-file `stat.Blocks*512`, not directory or metadata blocks. Group expansion is logical bytes decoded for a uniformly selected record, not device reads. Family source files and tools are recorded in `code/corpus.json` and `raw/papers.tsv`. Dirty historical fixture archives are not used.
