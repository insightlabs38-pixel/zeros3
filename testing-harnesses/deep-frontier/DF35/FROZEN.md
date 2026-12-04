# DF35 frozen confirmation (committed before any holdout input was fetched)

Mechanism under test: small-record pack context (`chooseSmallRecordContext`, zeros3.go) with
`smallContextBytes = 16 KiB`, `smallContextMinRecords = 64`, 256 training / 512 held-out samples split by
digest, admission when the scaled held-out saving exceeds 1.25x both stored copies. Selected on the dev
panel only (npmA, jsonA, synth 20K, ts-js, rnd; raw/dev-*.jsonl). No parameter changes after this commit;
any later tuning needs a fresh holdout.

Incumbent: DF34 close 1f2444e (engine 07c18cfa). Candidate: this commit's engine. Same harness
(`code/zeros3_f16_cost_test.go`, F16's cost harness + deep verify), same inputs, F16_MAINT=1 chain
(gc, repack -compress -recompress max-live 100, compact, gc), F16_VERIFY=1, one 4-vCPU host, lanes run
sequentially, no concurrent qualification.

Holdout inputs (fetched after this commit by `code/fetch_df35.py`, npm sha512-verified):
- H-npm, H-json2, H-ver: F16's holdout families (never measured by DF35 or against this mechanism).
- D-npm (new): lodash-es 4.17.21, @babel/runtime 7.26.0, zod 3.24.1, @types/node 22.10.2, ajv 8.17.1.

Rules (primary metric: final authoritative allocation, st_blocks, after the maintenance chain):
- R1 each small-object family (H-npm, H-json2, D-npm): candidate <= incumbent.
- R2 aggregate of the three small-object families: candidate <= 0.97 x incumbent.
- R3 large-object controls (H-ver; rnd from dev): |change| <= 0.5%.
- R4 reads after maintenance: GET p50 and HEAD p50 <= 1.25 x incumbent per family; every object SHA-256
  checked by the harness; `Verify(true)` passes in every lane.
- R5 maintenance wall <= 4 x incumbent per family (background work; dev showed 1.5-2.5x at 16 KiB).
A failed rule is reported as such; the mechanism is not re-tuned on holdout data.
