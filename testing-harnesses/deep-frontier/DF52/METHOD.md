# DF52 method

1. Reconcile: DF51 closed DF51_PARTIAL (e4958a4f, engine e240c249). Objective chosen from DF44 D44-I1 / DF47
   D47-I4 (duplicate pack framing, 22% of small-object stores) as the highest measured structural cost that a
   compatible, fenced format change can remove without touching authority, journal or S3 semantics.
2. Phase A inventory (raw/dev/phaseA-*.jsonl, DF47 F16 harness): synth 10k x 1 KiB after maintenance 8.45 MB:
   chunk payload 4.13, manifests 1.56, framing 1.92 (record headers 0.88 + index 1.04), journal 0.79. Every
   object is two pack records (chunk + manifest), so framing is 192 B/object. J2 (`bin`) lane journal 2.8 MB.
3. Authority map (DESIGN.md): which header bytes are facts (digest = content identity, lengths, codec) and
   which are re-derivable (the header copy of the digest: recomputable by decode + SHA-256; the index offset:
   recomputable by contiguity). Readers inventoried: 100 sites of the record header size in zeros3.go
   (reads, run reads, span reads, dictionary reads, verify, exact verify, scrub repair, locator run/generation
   bounds, remote stub overlay and checks, replication prefetch, stats and estimates).
4. Design decision ledger (LEDGER D52-D*): format 2 header (anchor + lengths + codec); index unchanged (locator
   generation rows embed index entries; remote stubs carry the index; open needs the digest).
5. Admission revised after the first full discovery run: lazy fencing in maintenance broke the G1
   `format-stable-under-maintenance` invariant, so the fence moved to store creation plus explicit migration.
6. Tests: native unit/integration (`TestDF52*`), legacy-premise pins for old-binary tests (ZEROS3_PACK_FORMAT=1,
   the same way DF40 forms are pinned), SIGKILL crash matrix, prior-build refusal, remote stub, fuzz, mutants.
7. Dev screen (raw/dev/d1-*) then frozen holdout h52 (FROZEN.md before generation), then strict qualification.
