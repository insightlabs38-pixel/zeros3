# DF47 · Reuse-preserving repack under a live-content contract

**Verdict: DF47_PARTIAL.** One native carry mechanism is adopted and confirmed, and one DF46 retention defect is
repaired. The principal question, keeping cold dictionaries through churn, stays open under the contract.
No format change.
- **Plain carry (M1):** hot/warm repack now copies self-contained DEFLATE records, and raw records of compressed
  packs, byte for byte. Before, it re-encoded them to identical bytes. Each copy is decoded and digest-checked;
  publish verifies again; `repack -recompress` still re-encodes everything.
- **Live-cover contract (repair):** a context kept from a source pack must consist only of bytes that live
  records of the new pack hold. This covers DF46 cold dictionaries and DF47 preset contexts. DF46 kept dictionaries
  that held bytes of deleted and pruned versions (dev audit: 614 deleted-only windows in 2 kept dictionaries).
  A dead-record screen refuses those keeps cheaply; a keep still needs the full live check.
- **Preset keep (M2)** copies DF35 small-record contexts and their records. It works on consolidation and moves,
  but churn almost always refuses it, because a deleted object's manifest is unique.
Engine `zeros3.go` `470f6612…` (= frozen h47b candidate `36a94535…` + source-map renumbering); DF46 `d8929699…`.
[Design](DESIGN.md) · [Method](METHOD.md) · [Frozen rules](FROZEN.md) · [Ledger](LEDGER.md) · [Ideas](IDEAS.md) ·
[Reproduce](REPRODUCE.md)

## Phase A (`raw/phaseA`)
- Warm repack: 86-100% of live stored bytes came out byte-identical after a full re-encode (gnet, zsrc,
  zbin 8.1 MB DEFLATE + 6.6 MB raw). Small objects: preset records were re-coded under a re-selected context.
- Cold: LZRC encode was 37% of a lifecycle round, much of it re-trying raw (incompressible) records.

## Confirmation (8 epochs of overwrite/delete/new keys, prune keep 1, gc+repack; warm and cold; 3 reps)
| rule | h47 (`raw/h47`, first candidate) | h47b (`raw/h47b`, + dead screen) |
|---|---|---|
| R1 exact current + historical reads, verify -deep | PASS | PASS |
| R2 no deleted-only context windows | FAIL as written (audit over-broad, see below) | PASS (corrected audit) |
| R3 warm CPU vs DF46 | FAIL (geomean 0.918; synth 1.153) | FAIL (0.942; H47b-small 1.064, +0.03 s) |
| R4 cold CPU vs no-carry | FAIL (crypto 1.154, small 1.125: precheck waste) | PASS 0.968 |
| R5 bytes / R6 writes / R8 files | PASS | PASS |
| R7 GET p99 | FAIL (rnd cold 1.396, 48 objects) | PASS |
- Warm CPU where records are copied: crypto 0.873, compile 0.770, rnd 0.78-0.85 of DF46. Bytes, writes and pack
  count were unchanged.
- h47 R2 was failed by contexts in packs not rewritten that epoch, which still hold their dead records. The
  no-carry arm showed the same windows, and no candidate keep happened in those runs.
- Disclosed cost of the repair: cold churn returns to re-encoding. Cold CPU vs DF46 was compile 1.35, crypto 1.42,
  synth 1.22-1.24, binaries 0.81-0.97. DF46's h46 saving on such families came from keeping deleted bytes.

## Correctness and qualification
