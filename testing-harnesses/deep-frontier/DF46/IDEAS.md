# DF46 ideas (stable IDs)

| ID | mechanism | measured opportunity (source) | constraint / risk | exact next experiment | owner |
|---|---|---|---|---|---|
| D46-I1 | First-pass LZRC parse (unchanged by DF46) | record encode ~73% of first cold CPU on units, `find` 42% on binaries (`raw/phaseA`, `raw/dev`) | output-identical speedups are free; a cheaper parse changes bytes | per-function cycle profile of `parse`/`find` on zbin; bounded chain walk with exact early exit; measure bytes and CPU on DF46 dev | DF47 (cold codec) |
| D46-I2 | Cheaper DF33 trials | depth-4 trials: trial time -25..40% on text, -6% binaries; 1/6 batches chose a dictionary 1.7 KB worse (`raw/dev/selscreen.txt`) | selection is ~15-20% of first cold CPU: ceiling ~5-8% | depth-4 ranking then a full trial of the top 2; regret and CPU over >= 20 batches | DF47 |
| D46-I3 | Reuse the winning trial's probe blocks | the winner's probe = first blocks of <= 32 records, coded twice | <= probe/total (~2.5% on units) | keep the winner's trial outputs keyed by (block digest, dictionary digest) inside one staging | low |
| D46-I4 | Multi-dictionary cold packs | merging two families re-codes the minority 57% larger (units: 341 -> 536 KB) | a format change (record cites its dictionary already: codec-6 header carries the digest; a pack index of several dictionaries + fence) | prototype a pack with two codec-7 records, refuse on DF45 reader, measure pack count vs bytes | DF47 (format owner) |
| D46-I5 | Family threshold economics | families stay apart at >= target/8 logical: +1..2 cold packs on units/zbin dev | remote request count and per-pack overhead vs bytes | sweep target/8, /4, /2 on a long deletion timeline (10 rounds), count packs, bytes, CPU | DF48 (scheduler) |
| D46-I6 | Transport for rebalance recode/warm->cold | only cold->cold carries transport; warm DEFLATE records are always re-coded | different codec: no transport possible | none (negative by construction) | - |
| D46-I8 | Manifest-size-independent maintenance cuts | maintenance batch cuts count manifest bytes (timestamps): a cut moves by one record, so leads and cold layout change (3/12 runs of the unit fixture under load; 0 of 33 harness reps) | changes hot/warm maintenance layout | cut on data bytes only (manifests nominal) or order cold carries by namespace walk (localityOrder); repeat the A/A under load | DF47 |
| D46-I9 | Kept-dictionary size bound | H46b-cjs: a 230 KB source dictionary exceeds DF33's bound for the shrunken batch (2.87 MB/16), so it re-selected (life CPU 0.999x) | bound vs retention guard overlap | bound by the source packs' logical (srcLogical/16) when retention > 3/5; dev then fresh holdout | DF47 |
| D46-I7 | Cross-generation layout under policy change | packLead keeps order stable for unchanged records; deleting a lead record re-orders packs | layout churn after deletions | measure batch-membership churn over a 10-round deletion timeline | DF48 |

Negative / not adopted in DF46:
- D44-I7's hypothesis (parallel staging order) is false: identical stores give bit-identical cold packs with 4
  workers. The variance came from pack-ID order (manifest timestamps), fixed by M1.
- Early stop over COVER sizes: nets are mostly monotonic, so it saves little and chose worse once (1/6).
- Keeping a dictionary without families (dev rep 1, H44-units): CPU 0.29x of base but bytes +0.6..7% depending on
  the base's layout mode. Families removed the byte loss.

## Handoff to DF47 / DF48 (successors not launched)
- Transportable unchanged: codec-6 cold records when their pack's codec-7 dictionary stream is copied verbatim
  (same block size). Not transportable: DEFLATE/preset records (context is per pack and re-selected), any record
  whose new pack has another dictionary. Dictionary identity = SHA-256 of its bytes; the stream (not the bytes)
  defines the decode model, so the stream must be copied, not re-encoded.
- Stable context identity: packLead (first live data record) orders packs; family key = source dictionary
  digest. Packing is deterministic given identical live content (TestDF46ColdLayoutDeterministic).
- Read/proof constraints: a transported payload is decoded and digest-checked before staging; publish verifies
  every record again. No cache hit is proof.
- Re-encode costs: see README (h46). Format debt: none added.
- DF48: dirty inputs that end reuse: a record deleted or rewritten (live set), source pack damage (decode
  miss), dictionary family under target/8 (or under the consolidation floor), a codec/blockLog change. No
  persistent planning artifact was added, so nothing needs invalidation.
