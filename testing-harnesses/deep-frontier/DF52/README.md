# DF52 · Compact physical framing and unified metadata architecture

**Verdict: DF52_PARTIAL.** One native persistent-format mechanism is adopted: **pack format 2**, a 16-byte
record header (8-byte digest anchor, u24 lengths, codec) in place of the 44-byte header that repeated the full
SHA-256 already stored in the index. On a fresh frozen holdout, small-object stores after maintenance shrink by
2.1-11% (authentic aggregate 0.976x, framing 0.708x in every family) with no CPU, read or open regression.
PARTIAL because the wider metadata question is not answered: inline single-chunk manifests, journal/manifest
facts, index v3 and format 2 segments were not attempted (IDEAS D52-I1..I5).
Engine `zeros3.go` `b79f37c7…`; DF51 `e240c249…`.
[Design](DESIGN.md) · [Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Ledger](LEDGER.md) · [Ideas](IDEAS.md) ·
[Reproduce](REPRODUCE.md) · [Handoff](HANDOFF.md)

## Phase A (DF51 engine; `raw/dev/phaseA-*`)
synth 10k x 1 KiB after maintenance: 8.45 MB = chunk payload 4.13 + manifests 1.56 + framing 1.92 (record
headers 0.88, index 1.04) + journal 0.79. Every small object is two records (chunk + manifest): 192 B framing.
The header's digest copy is reconstructable (decode + SHA-256); the index's offset is reconstructable (contiguity).

## Mechanism (DESIGN.md)
- Format 2 changes only the record header; index entry, footer, body identity, codecs unchanged. Content is
  proved only by hashing decoded bytes (both formats). The header still binds each record to its index entry.
- Fence `packhdr2`: recorded at store creation, or by `zeros3 repack -apply -pack-format 2` (migration; records
  the fence first, rewrites every format 1 pack). Routine maintenance never moves a store's format (G1).
  Older builds refuse a format 2 store by name before mutating it; `ZEROS3_PACK_FORMAT=1` keeps format 1.
- Mixed format 1/2 stores; per-pack format in locator runs/generations; remote stubs keep their pack's format.

## Frozen holdout h52 (FROZEN.md before any input; `raw/h52/rules.txt`): R1-R7 PASS
| family (3 reps) | alloc after maint | after cold | framing |
|---|---|---|---|
| H52-inc /usr/include (4296) | 0.979 | 0.975 | 0.708 |
| H52-tz zoneinfo (454) | 0.943 | 0.948 | 0.708 |
| H52-mime (925) | 0.969 | 0.957 | 0.708 |
| H52-go GOROOT/src/go (559) | 0.972 | 0.973 | 0.708 |
| H52-json synthetic 20k small | 0.890 | 0.899 | 0.708 |
| H52-rnd synthetic 5k x 1 KiB | 0.963 | 0.963 | 0.708 |
| H52-bin 4 large ELF (control) | 0.999 | 0.980 | 0.708 |
Realized saving = 28 B x records within allocation rounding in every family (R2). CPU geomeans: maintenance
0.964, cold 0.969, PUT 0.997; GET p50 1.036 / 1.018; cold open 1.030 (H52-bin GET p50 1.30 on 4 large objects).

## Correctness and qualification (LEDGER)
- `TestDF52*`: format 2 round trip with an index-free recovery oracle; partial migration with mixed packs
  (canonical and locator-generation open); header/index/payload damage and resealed wrong anchors, lengths and
  mappings; DF51 binary refusal; 15 real SIGKILL cuts of the migration; remote stub; locator run entry; fuzz.
- Mutants: 10/10 killed (M7 after adding a test). Old-binary tests pin format 1 like their DF40 pins.
- Final engine b79f37c7 (= frozen candidate), test binary c43e3da9, production 24176c15. fast PASS (on test binary 1520d319, before the G1 class edit);
  root-qualify strict PASS 2315 = 2067 + 248 (+8 DF52 tests, none removed, no status change; one prior-failure
  ack: TestOrdinaryOpenUsesNamespaceCheckpoint, DF46's flake, 0/40 base and cand); authority PASS with no ack:
  hook 1958 + 237, native 109 + 11; G1 ledger exit 0 (316 tests, 36 invariants); targeted race 134: 128 + 6
  skip, 0 races; fuzz 149k execs; static PASS (reproducible 452bb165, stdlib only, identities, 0 trailers).
- Attempt 1 of authority (raw/authority-attempt1) failed two DF52 fixtures under the hook (CDC pack counts ->
  `g1CDCSpecific("layout")` + ledger rule) and FB03 (DF40-DF49 hook flake, base 6/20, cand 3/20).
- NOT RUN: real cloud / WAN (local signed remote lane via existing tests only), multi-hour lab, full race,
  ENOSPC lanes specific to format 2 (the builder path is unchanged apart from header bytes).
