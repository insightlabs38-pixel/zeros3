# F44 state

Status: active
Owner token: 04c0d750405e6f7c2263f2c658a61c05
Lease: expires 2026-12-16T10:08:36Z (renewed every <=40 min)
Branch: audit/f44-persistent-llm-kv-cache-storage, directory testing-harnesses/audits/F44 only. Branch base 71678f1da (audit base used by F31-F43).
Engine pin: research/next 748c359bbc78c0099baef4b1df999547d66243c1 (DF112_COMPLETE DF113_COMPLETE DF112_DF113_INTEGRATED; tested tree 871b634a3,
validate.sh fast PASS and authority PASS, receipt DF113/raw/qualification.txt; later commits change only DF112/DF113 state/report files).
Latest fully qualified published research/next at claim; planning anchor aad58753e (F42/F43 pin) is its ancestor.
Predecessor: F43_COMPLETE close c3988bc00 (results 15fb27caf), lease released 2026-12-16T08:25:30Z, renewer stopped, only
testing-harnesses/audits/F43/ changed over 71678f1da, author/committer insightlabs38-pixel, no trailers; verified 2026-12-16T08:28:25Z.
Checkpoint: dev captures/layouts/store/lifecycle/prototype done; FROZEN.md + code frozen. Next: held-out (seed 4402, Qwen2.5-0.5B bf16, pythia-160m fp16).

## Remaining obligations
- A real small-model KV captures (two architectures incl. GQA), geometry/entropy/prefix/determinism characterization; ZeroS3 default/archive/file profiles.
- B exact representations (whole, CDC, per-layer/token block objects + manifest, cohorts, shuffles/XOR/entropy), read paths, native prototype.
- C identity/eligibility key, namespace isolation, lifecycle/corruption, recompute vs load economics with shaped RTT/bandwidth.
- Held-out runs per FROZEN.md; focused tests; README/IDEAS; close.
