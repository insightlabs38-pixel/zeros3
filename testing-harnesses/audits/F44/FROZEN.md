# F44 frozen spec (committed before any held-out capture or run)

Pin: research/next 748c359bb. Engine worktree = pin + patches/planes-codec8.patch (reproduced by code/apply_planes.py).
Code frozen at this commit: code/*.py, code/*.go.txt (build tag f44lab). Later changes must be labelled post-freeze in README.

## Held-out set
- Prompts: `gen_workloads.py --split held --seed 4402` (Go stdlib doc.go comments + /usr/share/common-licenses), one spec per tokenizer.
  Dev used seed 4401 on Python docstrings + repo markdown; no held text was opened during development.
- Models (never captured during dev): Qwen/Qwen2.5-0.5B bf16 (GQA 14q/2kv, 24 layers) and EleutherAI/pythia-160m fp16
  (MHA, 12 layers). Inert safetensors only, local files, `trust_remote_code` off, SHA256SUMS recorded.
- Runtime: torch 2.15 CPU, transformers 5.27.1, sdpa, 4 threads. Same capture probes as dev.

## Comparators
- `ideal`: unique token rows of the request lineage x bytes per token (exact prefix sharing, no compression).
- Stored-subject layouts (layouts.py): `hf` layer-major safetensors per request, `tok` token-major single tensor,
  `c256` LMCache-style 256-token objects, `b16` vLLM-style 16-token blocks; variants `reuse` (stored prefix + suffix,
  the way a cache-reusing server produces bytes) and `indep` (every request fully re-prefilled).
- Engine arms (TestF44Store): `cdc` default PUT + online maintenance; `cdc+rc` + `repack -compression auto -recompress`;
  `planes+rc` same with pack codec 8 enabled; `opt`/`opt-arch` AuthorityOptimize mixed/archive. Filesystem = raw bytes.
- Reads: interleaved arms, first arm repeated as A/A, whole/prefix-quarter/4 KiB interior, every read checked by SHA-256.

## Hypotheses and scoring (each scored pass/fail per held-out model; dev values in brackets)
- H1 layout: alloc of `tok-reuse` and `c256-reuse` under `cdc` <= 1.05 x ideal; `hf-reuse` >= 1.05 x ideal. [p70 0.99-1.00 / 1.065]
- H2 identity of bytes: in reduced precision (bf16/fp16) `indep` produces key conflicts (same token-chain key, different bytes)
  for c256 or b16, and full-prefill prefix rows differ from shorter-prompt rows. [smol: 11/261 conflicts]
- H3 default policy: after `cdc` + maintenance >= 95% of KV records stay codec 0 (raw) and alloc >= 0.97 x shipped unique.
- H4 planes codec: `planes+rc` stored pack bytes <= 0.95 x `cdc+rc`; median whole-read throughput >= 0.70 x `cdc+rc`;
  all reads exact; verify -deep clean. [smol fixture 0.942]
- H5 ZN7 optimize: `opt` whole-read median throughput < 0.5 x `cdc` on every set where it applies changes.
- H6 eligibility: a key of token chain only (vLLM/LMCache style) is insufficient: at least one held-out probe shows equal
  token prefix with different bytes across runtime geometry (threads, batch, prompt length or decode vs prefill).
- H7 economics: measured CPU prefill fit + simulated link gives a load-vs-recompute breakeven bandwidth; held-out
  breakeven within 2x of the bytes-per-token / prefill-seconds-per-token ratio of that model (sanity of the model).
- H8 exact reuse: whole-object read-back from ZeroS3 is byte-identical (SHA-256) for every held-out object in every arm.

## Rules
- Two held-out store runs: the scored run and an A/A repeat of the first arm inside it; no tuning after seeing held-out.
- Measured (CPU, this container), simulated (link RTT/bandwidth arithmetic) and modelled (GPU FLOP rate) results are
  reported separately. Concurrent CPU jobs during a timed run are recorded as contention.
