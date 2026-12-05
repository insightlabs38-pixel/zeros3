# DF40 frozen rules (integrated metadata A/B) — committed before any holdout fetch or run

**Workload.** `TestDF40IntegratedProfile` (`zeros3_df40_profile_test.go`). It uses only APIs that both engines have:
- versioned PUTs of every input object, with a content type and two user-metadata keys;
- 4 churn rounds, each touching every key once: 20% overwritten with an edited body, 3% deleted (re-put next round),
  2% copied;
- an exact history prune (keep the last 2 versions);
- close, then offline `gc -apply` (the candidate seals there, policy minimum 1 MiB);
- reopen with the checkpoint and with a full replay (median of 7 each), deep verify, and a read of every object
  against its SHA-256.

**Arms.** Incumbent: the DF39 engine (`a87a40f`, `DF39 close`). Candidate: the DF40 engine as of the last commit
that changes this file (engine sha256 recorded in `raw/ab-holdout/engines.txt`), with the same test file. Driver: `code/ab.sh`, arms interleaved, 3 repetitions per input, on an idle
machine (no qualification, build or other benchmark running). Rules: `code/rules.py`.

**Development inputs** (`raw/ab-dev`, seen while building): npmA and jsonA (DF35 dev pins), `synth:20000:1024:7`
and `synth:100000:256:1`, workload seed 1.

**Holdout inputs.** None has been fetched or run before this commit. Workload seed 4040 for all:
- H40-npm: vue 3.5.13, lit 3.2.1, immer 10.1.1, luxon 3.5.0, marked 15.0.4, handlebars 4.7.8, socket.io 4.8.1,
  mongoose 8.9.0 (whole packages).
- H40-json: the `.json` files of cldr-dates-full 45.0.0.
- `synth:200000:192:4001` (the 10^5-object metadata lane) and `synth:30000:2048:4002`.

Packages are fetched by `code/fetch_df40.py df40` (npm integrity checked) after this commit. None of them was fetched
by F15, F16, DF35 or DF40 development.

Metadata bytes are the allocated bytes of `journal/` (log, ack, checkpoint, sealed history) plus the engine's
manifest bytes (`stats` ManifestFileBytes). Ratios are candidate/incumbent medians per input.

| rule | what | pass when |
|---|---|---|
| R1 exactness | every run of both arms | the test passes: reads exact, deep verify OK, no failure |
| R2 metadata bytes | journal dir + manifests | geomean ≤ 0.60 and every input ≤ 0.75 |
| R3 store bytes | all allocated bytes | every input ≤ 1.00 |
| R4 reopen | open with the checkpoint | geomean ≤ 1.00 and every input ≤ 1.25 |
| R5 full replay | open without a checkpoint | geomean ≤ 1.10 |
| R6 write path | ingest + churn wall | geomean ≤ 1.05 |
| R7 memory | peak RSS (VmHWM) of the run | geomean ≤ 1.05 and every input ≤ 1.10 |
| R8 gc | offline gc wall (candidate includes the seal) | geomean ≤ 1.50 |

The rules are applied once to the holdout. A failure is reported as such, not re-run. Rule thresholds were set
from the development A/B (`raw/ab-dev/rules.txt`), which is reported separately and does not count. R7's per-input
bound is 1.10 because the incumbent alone varied 59–64 MB (8%) across repeats of one input. The development A/B
ran before the seal-verification allocation fix (`raw/ab-dev` engine hash), and failed the per-input bound there
(synth20k 1.11).
