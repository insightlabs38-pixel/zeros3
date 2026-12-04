# DF32 frozen rules

## Exactness contract (fixed 2026-12-04 ~05:10Z, before any change was measured)
1. Every adopted change is exact: on every lane the plan digest (ordered change list), planned bytes, and after
   `-apply` the published records and `verify -deep` must equal the incumbent's. A change that alters any of them is
   not a DF32 optimization.
2. Differential tests at 1 and 4 workers and in pool, reversed and shuffled orders must show identical option
   graphs (`df24Sig`), encode, verification and work counts, plan-cache use, reports and published records.
3. CPU and wall are reported separately; no parallel gain is reported as a CPU reduction.
4. Online passes (DF27 `yield`) keep serial planning.

## Holdout (fixed 2026-12-04 ~05:25Z, before fetching; not used during development)
Corpus: binary release families never used on the DF32 dev panel (text, tar and JSON families): helm 3.16.0-3.16.3,
ripgrep 13.0.0/14.0.3/14.1.0/14.1.1 (musl), yq 4.44.1/.2/.3/.5, fetched with the DF30 `REPRODUCE.md` commands and
checked against `DF30/corpus.sha256`. Store: `ingest.py` unchanged (DF28 s3lane workload over that directory: the
three families as `hist/`, plus its seeded 16 x 1 MiB random and 256 small objects), 4 signed PUT streams.

Engines: incumbent = research/next `07639e8` built as is; candidate = the DF32 close engine. CLI defaults, cold plan
cache, fresh store copy per lane, one lane at a time on the dev host. Lanes, incumbent and candidate each:
plan-only at 4 cores, plan-only at GOMAXPROCS=1, `-apply` at 4 cores with `verify -deep` and `reads.py` (every
object whole plus one 64 KiB range per object >= 1 MiB, SHA-256 against ingest).

Decision (exact lane, E):
- Exactness gate (all required): identical plan digest and planned bytes on every lane pair; identical change list,
  applied/written counts after apply; verify -deep clean; every read exact. Any miss -> the change set is rejected.
- DF32_EFFECTIVE: gate held and the 4-core plan+apply lane uses >= 25% less CPU-s and >= 25% less wall than the
  incumbent's.
- DF32_PARTIAL: gate held and either CPU-s or wall is >= 10% lower, but not both >= 25%.
- DF32_NEGATIVE_WITH_EVIDENCE: gate held but neither improves 10%, or the gate fails.
- The 1-core lane is reported as the CPU reduction that does not come from parallelism; max RSS is reported and not
  gated (the soft-limit policy trades RSS for CPU by design).
