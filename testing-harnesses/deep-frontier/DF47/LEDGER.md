# DF47 LEDGER

## Claim
- Run token: 2c5284a3d0c09c0ffc94ee4cb01f047c
- Claimed: 2026-12-06T23:25:34Z, lease until 2026-12-07T00:10:34Z
- Source: research/next 1c8e7a66 (DF46 close, DF46_PARTIAL), engine d8929699
- Frozen main: 2ac9caba60cc050a595cefef7b791aa718803c0e (untouched)
- Heartbeat 23:37Z (entry mis-stamped 23:43Z; lease until 00:22Z): Phase A traces done, M1 (plain carry) prototype in tree

## Reconciliation (23:25-23:35Z)
- Predecessor: DF46 close `DF46_PARTIAL` 1c8e7a66 (engine d8929699): root-qualify 2273 = 2025 pass + 248 skip;
  authority hook 1916 + 237, native 109 + 11, G1 PASS. Adopted M1 lead order + cold carry (LZRC records with kept
  dictionary). Handoff: D46-I4 multi-dict packs, I8 manifest-independent cuts, I9 kept-dict bound.
- Audit branch audit/df-f7-f14 at b965e7f6 (F21 close NEGATIVE): F21-I003 "carry coded records through repack"
  is this batch's question. No later Duet commits.
- Heartbeat 23:56Z: lease until 2026-12-07T00:41:28Z; M1 plain carry, M2 preset keep, live-cover guard in tree (dev)

## Decision ledger
- D47-D1 (Phase A, `raw/phaseA/survival.txt`, DF46 engine, F16 lane + `code/survive.py`): per-record fate across
  each maintenance pass. Warm (hot/warm DEFLATE) repack re-encodes every carried record: in life round 2,
  86-100% of live stored bytes came out byte-identical (gnet 870 KB codec 1, zsrc 1.45 MB, zbin 8.1 MB codec 1
  + 6.6 MB raw): pure wasted encode. Small objects (synth) are preset records (codec 4) whose DF35 context is
  re-selected every pass: 7.6 MB recoded. Cold: DF46 transports LZRC records, but raw records (zbin 13.2 MB) are
  re-tried through LZRC each pass (`cold-life1-zbin-profile.txt`: encode 37%, decode 45%).
- D47-D2 (M1, plain carry): a codec-1 record is a function of its bytes and the coder, so a replacement that
  would code it alone (no preset context for it, no restartable blocks, not cold LZRC) may copy it. Raw records
  copy only from packs their writer compressed (DEFLATE failed 1/16 and would again); into cold only from a pack
  with the very dictionary kept. `repack -recompress` re-encodes everything (explicit refresh). Each copy is
  decoded and digest-checked; publish verifies again. Plan change: first hypothesis was codec 1 only; raw added
  after the cold profile showed LZRC retries of incompressible records.
- D47-D3 (M2, preset keep): DF35 contexts are DEFLATE presets: a codec-4 record depends only on its bytes and the
  context, so a replacement that keeps the source pack's context (codec 5 copied verbatim) may copy the records.
  Rule mirrors DF46 keepDict: family >= 1/2 of the batch's small bytes, >= 64 small records, retention > 3/5.
- D47-D4 (contract repair, found while building M2): a kept context can hold bytes of records deleted since it
  was chosen; DF46's keepDict kept such dictionaries with no check, extending retention of deleted content
  (prompt: not authorized). Debug census on dev churn (synth, gnet, 3 epochs): refused contexts had 49-2800
  uncovered bytes in runs up to 364 bytes, i.e. real deleted content, not artifacts. Adopted `liveCovered`:
  every byte of a kept context (LZRC dictionary or preset) must lie in a 16-byte window of a live record the
  replacement carries, or in a joint of a live record suffix + prefix (DF33/DF35 concatenate samples). The live
  records are decoded once for the check; their payload digests let transport skip a second decode. Refusal =
  incumbent fresh selection. First version (check after staging, restage on failure) wasted a full staging
  pass (synth cold 18.0 vs 14.1 s): replaced by the pre-check before any analysis of holdouts.
- D47-D5 (D46-I9): with retention > 3/5 the keep bound is also srcLogical/16 (the DF46 fixture's 1/20 deletion
  otherwise re-selected); DF46 tests now delete objects whose bytes live elsewhere (`df47Covered`): their
  premise (deleting unique bytes and still keeping the dictionary) is exactly what D47-D4 forbids;
  TestDF47KeepRefusedForDeletedBytes keeps the original fixture and asserts refusal + no dead-only window.
- D47-D6 (dev arms, 1 rep, 6 epochs, `raw/dev1/summary.tsv`): warm gnet CPU 0.74x DF46 (plain 192 + preset 609
  copies); cold churn with the guard returns to the no-carry cost (gnet 1.57x, synth 1.22x DF46; nocarry 1.62x,
  1.15x); noguard (DF46 semantics + M1/M2) 0.87x/0.73x. The DF46 cold saving on churned families came from
  retaining deleted bytes.
- Heartbeat 00:08Z: lease until 2026-12-07T00:53:51Z; M1/M2/guard + tests; regression subset running
- 00:20Z FROZEN.md committed (h47) before assembling the holdout; lease until 2026-12-07T01:05:42Z
- 00:24Z tests: TestDF47PresetKeep moved to consolidation (deletions kill unique manifests, which a
  context may sample: refusal there is correct and digest-dependent); TestDF47KeepRefusedForDeletedBytes asserts
  the contract (no deleted-only window in any context) every run, refusal count only on the deterministic cold
  fixture. Mutation (liveCoverCheck off): cold fails 4/4, hot contract check fires 3/4; guarded 10/10 pass.
- 00:24Z h47 assembled (manifest sha256 57fb300b; crypto 1240 obj 14.8 MB, small 2632 obj 2.4 MB, bin 10 obj
  25.0 MB, rnd 48 obj 9.4 MB); base.test 81307908, cand.test 9d7e1d97 (engine 5a4a523e); run started.
- Heartbeat 00:24Z: lease until 2026-12-07T01:09:30Z
- Heartbeat 00:35Z: lease until 2026-12-07T01:20:31Z; h47 42/90 runs
- h47 (00:22-00:48Z, `raw/h47/rules.txt`): R1 PASS, **R2 FAIL** (cand max 908 dead-only windows), **R3 FAIL**
  (warm geomean 0.918; synth 1.153 over), **R4 FAIL** (cold vs nocarry geomean 0.990; crypto 1.154, small 1.125),
  R5 PASS, R6 PASS, **R7 FAIL** (rnd cold GET p99 1.396; 48 objects, noisy tail), R8 PASS. Candidate not adopted
  as frozen. Diagnosis (post-holdout, `raw/h47/r2-diagnosis.txt`): every cand run with dead-only windows kept no
  context (all keeps refused, 0 transported); the nocarry arm (no keep at all) shows the same windows
  (crypto warm 844/496, cold 57/226 identical seeds): contexts in packs not rewritten that epoch, which still hold
  their dead records under the 95% reclaim threshold -- incumbent behaviour, not a keep. The audit was over-broad.
  R3/R4: no keep survived churn on h47 (cold 13-15 refusals per run, 0 kept; warm preset 0 kept), so the
  live-decode precheck was pure waste (synth warm +8.6% vs nocarry, crypto cold +15%).
- D47-D7 (revision, labeled post-holdout): dead-first screen -- before the live check, decode the family's dead
  records (still in the doomed source packs, read only to test the context, never reused) and refuse at once if
  any context window occurs in them; only a family with no such hit pays the live check (still required for a
  keep, so acceptance stays exact). Audit corrected: count only contexts of packs holding no dead record. New dev
  evidence and a fresh confirmation (h47b) are required; h47 receipts kept unedited.
- Heartbeat 00:54Z: lease until 2026-12-07T01:39:19Z; D47-D7 dead screen + audit fix implemented; DF46/DF47 fixtures: deleted objects random (never sampled)
- 01:01Z dev2 (revision, 2 reps): R2 0 dead windows; cold vs nocarry 0.96 geomean; warm gnet 0.92, synth = nocarry. Froze h47b; lease until 2026-12-07T01:46:25Z
- Heartbeat 01:11Z: lease until 2026-12-07T01:56:44Z; h47b 32/90 (manifest ae3be332, cand.test dbc8fe0e, base.test 81315866)
- h47b (00:59-01:28Z, `raw/h47b/rules.txt`, candidate 36a94535): R1 R2 R4 R5 R6 R7 R8 PASS; **R3 FAIL** (geomean
  0.942; compile 0.770, rnd 0.852 PASS; H47b-small 1.064 with 72 copies, +0.03 s absolute, no escape for copying
  families as frozen). R4 cold vs nocarry geomean 0.968. R4b disclosed cand/base cold: compile 1.351, synth 1.221
  (DF46's deleted-byte keeps removed), bin 0.972, rnd 0.943. Zero deleted-only windows (corrected audit) in all arms.
- Root harness copies (f16cost-tagged) removed from the tree before qualification; kept in code/.
- 01:32Z final candidate 470f6612 (= 36a94535 + source-map line renumbering only; fast attempt 1 failed on the map, raw/fast/fast.log). Fast PASS (raw/fast/fast2.log). DF46 binary verify -deep of DF47 stores with plain and cold carries: OK (raw/oldreader.txt). Lease until 2026-12-07T02:17:10Z
- Heartbeat 01:42Z: lease until 2026-12-07T02:27:38Z; root-qualify running
- 01:43Z root-qualify (strict) PASS: 2280 = 2032 pass + 248 policy skip; +7 DF47 tests, none removed, no PASS->SKIP (raw/qual/added-removed.txt); costs-normal(.meta).json and baseline-normal.tsv refreshed. Lease until 2026-12-07T02:28:31Z
- Heartbeat 01:54Z: lease until 2026-12-07T02:39:01Z; authority running; static checks raw/static.txt (reproducible build 38b59300)
- 02:09Z authority: attempt 1 (raw/authority-attempt1) native PASS 109 + 11; hook lane 1922 + 237 + 1 fail
  `TestFB03_ConcurrentSinksLinearizable` ("chunk ... is not readable outside the retired packs"), the DF40-DF43
  known hook-only flake. Reproduced under ZEROS3_G1_RETIRE_ALL on DF46 10/40 and DF47 13/40, normal 0/40
  (raw/fb03). Acknowledged `prior-failure` (raw/ack-authority.tsv); resume 1 hit it again (same signature), resume 2
  PASS: hook 1923 + 237, native 109 + 11 (test binary c9e18856, production eecf4947). G1 ledger exit 0 (305 tests,
  36 invariants) with both lanes' evidence (DF47 rule added in z4/c1/g1_ledger.py).
- Lease until 2026-12-07T02:54:45Z
- 02:14Z targeted race (raw/race): attempt 1, 64 selected: 62 pass, 1 skip, 1 fail. The failure is
  TestDF35SmallContextFallsBackWithoutMembers: a data race on its own read-counting closure under parallel
  staging, identical on the DF46 engine (3/3), test unchanged since DF39. Rerun without it: 59 pass, 1 skip,
  0 races (D47-I7).

## Disposition
- Verdict **DF47_PARTIAL**. Adopted: M1 plain/raw carry, confirmed on copying families (h47 crypto 0.873; h47b
  compile 0.770, rnd 0.852 warm CPU vs DF46). Live-cover contract with dead-record screen: repairs DF46's
  retention of deleted bytes in kept dictionaries; zero deleted-only windows on h47b. M2 preset keep is adopted
  but rarely fires under churn. D46-I9 bound adopted.
- Failed as written: h47 R2 (over-broad audit), R3, R4, R7; h47b R3 (H47b-small 1.064, +0.03 s). Disclosed cost:
  cold churn CPU 1.22-1.42x DF46, which is the cost of not retaining deleted bytes.
- Final engine 470f6612 (frozen 36a94535 + source-map renumbering). Successor not launched; DF48 handoff in IDEAS.md.
- Close 2026-12-07T02:14:29Z: lease released by this commit (run 2c5284a3d0c09c0ffc94ee4cb01f047c).
