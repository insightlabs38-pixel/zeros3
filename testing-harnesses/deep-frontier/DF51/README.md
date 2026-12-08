# DF51 · Long-lived compression contexts and cold computational efficiency

**Verdict: DF51_PARTIAL.** Three native first-pass mechanisms are adopted and confirmed on a fresh frozen
holdout (first cold pass 0.905x CPU, churn maintenance 0.862x, cold packs byte-identical). The principal lifetime question has a measured negative answer: under DF47's live-cover contract,
no context-selection change tested makes cold dictionaries survive churn at an acceptable byte price. No
format change, no persistence, no new retention.
Engine `zeros3.go` `e240c249…` = frozen h51 candidate `a9881da2…` + a data-race fix found by the race lane
(same output; post-holdout packs identical in 7/7 families); DF50 `de677b0e…`.
[Design](DESIGN.md) · [Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Ledger](LEDGER.md) · [Ideas](IDEAS.md) ·
[Reproduce](REPRODUCE.md) · [Handoff](HANDOFF.md)

## Phase A (dev inputs; `raw/dev*`, `raw/matrix`)
- First cold pass (gnet): record LZRC coding 51%, dictionary selection ~33% (trials 22%, dictionary streams 7%,
  COVER 7%), DEFLATE check 4%, decode checks 6%. JSON logs: trials 43% > record coding 38%. Churn epochs (logs):
  trials ~55%, since the 256 KiB probe floor exceeds a quarter of small history batches.
- Inside LZRC: match finding 41% (chain and window loads), parse 45%, literal pricing ~10%.
- Dictionaries are refused under churn because 1-1.5 KiB of each lies only in dead records. Restricting COVER to
  windows that >= h sample records hold (exact 64-bit refinement) cut that to 4-63 B. Keeps still need h >= 4:
  at ~11% record death per epoch, one dead window refuses the whole family.

## Lifetime branch (rejected; `code/lifetime-cover.patch`)
| arm (8 epochs, dev) | maint CPU vs DF50 | dictionaries kept | bytes |
|---|---|---|---|
| shared-only h4, gnet / logs / synth | 0.64-0.72 / 0.99-1.02 / 0.59-0.73 | 5-6 / 3 / 1-3 (DF50: 0) | +2.7-3.0% / +0.3% / +27% |
| bounded hybrid (1-2% slack), gnet / logs | 1.02-1.13 / 1.58-1.80 | 3 / 0 | +-0.1% |
The hybrid seldom picks the shared candidate. It also loses DF47's dead-first screen, which refuses every
shared dictionary by design, so each refusal pays the exact live-cover pass (20% of CPU on JSON).

## Adopted (DESIGN.md)
- **D51-D1** LZRC literal-price memo per parse segment and lazy node reset: same streams (golden test vs DF50).
- **D51-D2** the winning dictionary keeps its probe codings; block 0 of a probed record is taken from them (an
  LZRC block is a pure function of dictionary, model, bytes, limit). In memory only; publish verifies as before.
- **D51-D3** staged trials: candidates more than 1/32 behind on every 4th probe block skip the rest.

## Confirmation h51 (FROZEN.md before any h51 input; `raw/h51/rules.txt`): R1-R7 PASS
- First cold pass, 7 fresh families x 5 reps: CPU geomean **0.905** (perl 0.83, py 0.88, ndjson 0.91, locale
  0.93, runtime 0.95, bin 0.95; random control 1.03); wall 0.96; cold packs byte-identical in every family/rep.
- Churn, 8 epochs x 2 seeds, 6 families: maintenance CPU geomean **0.862** (py 0.75, perl 0.80, runtime 0.82,
  ndjson 0.87, random 0.97, synth 0.99); final allocation <= +0.35%, byte-time aggregate +0.03% (D51-D3 choices).
- Exact current and historical reads and verify -deep in every run.

## Correctness and qualification (see LEDGER for receipts)
- Tests `TestDF51*`: reuse == fresh coding (incl. another block size), staged choices deterministic and within
  1% of full trials' actual stored bytes, LZRC golden digest = DF50. Mutants: 3 killed, 2 equivalent, 1 survived
  (kept-dictionary staging protection; coverage gap).
- Race lane attempt 1 on a9881da2 found a real data race in staged trials (two nil candidates shared one
  codings list; identical bytes written). Fixed by keying codings by candidate index (e240c249); rerun clean.
- At e240c249 (test binary `b09ae43d…`, production `71401617…`): fast PASS; strict root-qualify PASS 2307 =
  2059 pass + 248 policy skip (+3 DF51 tests, none removed, no status change; costs and baseline refreshed);
  authority PASS without acknowledgement: hook 1950 + 237, native 109 + 11; G1 ledger exit 0 (314
  tests, 36 invariants); targeted race 66: 55 pass + 11 skip, 0 races; static PASS (gofmt, vet, stdlib only, imports unchanged,
  reproducible build `472269e2…`, source maps, identity, 0 trailers). DF50 and DF51 binaries deep-verify each
  other's cold LZRC stores; cross `repack -recompress` selected no pack, so cross-rewrite is not exercised.
- NOT RUN: fuzz (no new parser or format), SIGKILL (no new durable state or publication boundary), full race,
  multi-hour lab, remote/WAN and real cloud (remote paths unchanged).
