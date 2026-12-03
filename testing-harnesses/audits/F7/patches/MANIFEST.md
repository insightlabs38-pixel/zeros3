# F7 candidate patches (audit artifacts only; not applied to any development branch)

## F7-002-feature-header-fail-closed.patch
- Base: `6e2496619e7ff0a93f32c761176511223993fc01` (zeros3.go, DF26 close on research/next). Scope: `authRecordFeatures` only (+13/−2).
- sha256 of the patch file: `89803f1574f0fe391208362704447b26c9d5114c3aec711f470e39c52a2af30a`; patched zeros3.go sha256 `44e5ea1ff8441ec868e93380e3a17bd40908221df0426a15dd67f8a1f9cb18c0`.
- Explanation: the delta fences (zw2, xd2, xd3, zn7, zn7iq3s) were derived from `casRead(rec.Pieces[0].SHA)`, and a read
  error meant "no fence", so a transient read failure between the closure check and the feature step let a version-3
  record become durable with FORMAT.json lacking `xd3` (a pre-DF25 build would then open the store and fail those
  reads instead of refusing the store). The patch reads the 5-byte header across pieces (as the export closure
  already does, zeros3.go:80880) and returns the read error, and returns the ZN7 IQ3 probe error instead of dropping it.
- Before/after reproducer: `code/zeros3_f7_feature_test.go` TestF7FeatureFloorTransientRead (hides the first
  piece only between hookAuthBeforeFormat and hookAuthAfterFormat). Base: FAIL (v3 record durable, no xd3, and a
  fault-free retry leaves it so). Patched: PASS (publish refused, optimize returns the error; retry publishes with
  xd3). Receipts: `raw/feature_floor_base.jsonl`, `raw/feature_floor_patched.jsonl`.
- Verification: `git apply --check` on a pristine worktree of the base: OK; applying it there reproduces the tested
  zeros3.go byte for byte. Focused regressions (`code/f7_regress.sh`): patched 31 PASS, 1 SKIP (TestDF24Scale,
  env-gated), 0 FAIL; base 30 PASS + the F7 reproducer FAIL. `raw/regress_F7-002.txt`. Full suite NOT RUN; race NOT RUN.
- Limitations: a transient header-read error now aborts the whole optimize run (the same as an existing Rep-form
  feature error); a per-candidate failure would be gentler. Old-build behaviour is from source (DF24-era
  xdParseHeader rejects version 3), not run against an old binary.
