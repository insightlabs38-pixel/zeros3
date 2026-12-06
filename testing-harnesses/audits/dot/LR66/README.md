# LR66: actual signed replay cache pressure

**PROMISING for capacity under deliberate pressure; not a default change.** The prototype changes the resident representation, not native XD wire or object bytes. On a local, real-signing ZeroS3 server, it reduced churn once the compiled programs filled the default cache. It did not demonstrate a broad service-time or CPU win against paired stock controls. Preserve the direct-lite and packed-only experimental code.

The fixture has 15 real target digests and 875 native frames, sourced across CLR releases, jq, Terser, ZeroS3 ELF text and newer official Go tools on amd64 and arm64. Using both Go architectures as data does not mean the serving process ran on both. Full stock frame charge is 34,784,349 B when all programs are compiled, not what every trace admits. The request schedule is generated and reproducible; baseline A/A controls use the same real signer, server, cache, and basis. There is no paid remote service or production traffic claim.

### Five paired runs, default 16 MiB under admitted pressure

| Compile policy | Frame-cache hits | Evictions | Compile elapsed vs stock | Request-window CPU vs stock | Signed p95 vs stock |
|---|---:|---:|---:|---:|---:|
| Stock | 337 | 886 | 1.00× | 1.00× | 1.00× |
| Stock A/A | 337 | 886 | 1.12× | 1.07× | 1.13× |
| Packed only | 349 | 831 | 1.03× | 0.98× | 1.02× |
| Original flat-packed | 429 | 677 | 3.83× | 1.18× | 1.13× |
| Direct-lite | 429 | 677 | 3.39× | 1.07× | 1.07× |
| Pressure-guarded direct-lite | 407 | 695 | 2.77× | 1.04× | 1.05× |

Ratios are median **within-process** ratios, not ratios of across-process percentiles. Reported compile and frame decode timers are section elapsed time; request-window CPU includes local signing, serving and response validation. For the 4 MiB independent stock fixture, direct-lite gained 216 frame hits but was 1.13× CPU and 1.24× p95, with high noise in A/A. A separate 4 MiB Go-amd64 case gained only 6. In the longer default-budget steady trace, compact modes often removed most evictions but added only 10 frame hits. Charged capacity is not RSS.

Interleaved two-store confirmation (18 process pairs, 82,800 signed reads) reaches the same decision. At 16 MiB, direct-lite reduced median evictions 729→543 but used 1.02× CPU and 1.01× p95; packed-only used 1.04× CPU with 293 rather than 281 frame hits. At 4 MiB on stock histories, packed-only had a limited 5.3% CPU and 6.0% p95 gain, with 452→554 frame hits. That is a useful next control, not a broad default win. [Interleaved data](raw/dual.tsv).

### Exactness, and a failed promotion gate

- 63,392 signed proof requests matched exact responses, range headers, and status. Under deliberate 16 MiB pressure, 10 of 2,300 stock/direct-lite requests differ in ordered logical basis reads, and 8 at 4 MiB. Every basis difference coincided with a change in ordinary vs compiled route, and no receipt differed within the same observed route, including packed/flat comparisons in the attribution run. Default direct-lite added 4,192 logical basis bytes across roughly 39 MB of basis reads. The strict whole-trace read-parity screen therefore did not pass. Compiled replay uses bounded batches while ordinary replay groups the whole frame's operations; different admission events can change their grouping without changing output.
- The separate direct-mode controls cover 82,600 synthetic range results and partial-error prefixes. Race qualification adds 224 concurrent signed ranges with 75 flight waits and 38 alternate builds; stock compile and admission controls also passed. The source deliberately leaves non-serving, proof/planner, and windowed compilation on the baseline representation.
- Early V2/V3 processes were noisier, including some apparently favorable default-pressure timing. The paired runs did not reproduce a clear benefit and the strongest cache-hit gains cost materially more compilation. The 15% gain across two independent pressured workloads and the neutral-control margin are not established. [Paper transfers](PAPERS.md), [workload and code](REPRODUCE.md), [paired data](raw/paired.tsv), [route receipts](raw/pressure-receipts-v4.tsv).
