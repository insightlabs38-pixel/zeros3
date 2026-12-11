# MA1510: independent large raw archive holdout

Freeze the all-raw, ≥4 MiB indexed-payload and ≥95% indexed-byte guard. Seven alternating pairs each on official Git 2.51.3 and FFmpeg 7.1.6 tar.xz bytes. Two negative controls are the first 2 MiB of FFmpeg stored in large chunks and the whole Git archive in tiny chunks. Whole-pack and per-record/block proofs stay intact; all 56 emitted indexes or no-index outcomes were exact.

| Large holdout | Stock → co-read file bytes | Stock → co-read calls | CPU median paired ratio | CPU pairs faster |
|---|---:|---:|---:|---:|
| Git | 15.75→7.88 MB | 316→76 | 0.957× | 5/7 |
| FFmpeg | 22.22→11.12 MB | 445→106 | 0.944× | 4/7 |

The negative controls took the original branch with identical file bytes and calls. Both large packs confirmed the file read reduction, but the CPU result did not meet the advance criterion in [PRECHECK.md](PRECHECK.md). Hold the default. An independent next experiment can aggregate several adjacent verified raw records into a bounded scratch window rather than using one syscall per record. Test exact sidecars again and require a new confirm set before a production recommendation.

Inputs: [Git](https://www.kernel.org/pub/software/scm/git/git-2.51.3.tar.xz), [FFmpeg](https://ffmpeg.org/releases/ffmpeg-7.1.6.tar.xz). Use the supplied hashes and test with the MA1502/1504/1506 helpers and MA1506 engine test diff at DF71/72; update the probe minimum from 1 to 4 MiB to match this holdout, and set `MA1510_CORPUS` to the input directory. These are file-layer counts, not cold-device or network measurements.
