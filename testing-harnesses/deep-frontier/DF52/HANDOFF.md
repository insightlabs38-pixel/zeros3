# DF52 handoff (evidence-ranked)

## Adopted contracts (zeros3.go; DESIGN.md)
| mechanism | contract | lifecycle |
|---|---|---|
| D52-D1 pack format 2 | 16 B record header (8 B digest anchor, u24 lengths, codec); index/footer/body identity unchanged; full SHA-256 of decoded content is the only content proof | persistent, per pack; mixed with format 1 |
| D52-D2 fence `packhdr2` | recorded at store creation or by `repack -pack-format 2` before any format 2 staging; never by routine maintenance; older builds refuse by name, before mutating | permanent once recorded (like pack codec features); legacy-copy destinations drop it |
| D52-D3 per-pack format plumbing | packInfo/packEntry/locator run byte 2/locator generation binding/remote stub header carry the format | derived; rebuilt from pack headers |
| D52-D4 writer-accurate estimates | repack/rebalance BytesWritten estimates use the writer's framing | none |

## Residual costs (h52, dev Phase A)
- Framing after maintenance is 68 B/record (16 + 52 index): 0.708x of format 1, every family.
- Each small object is still two records (chunk + manifest): manifest ~156 B stored + 68 B framing (D52-I3).
- Segments and pre-maintenance stores keep 44 B headers (D52-I2); journal 9% of synth store (D52-I5).
- Planners price format 1 framing (D52-I4, conservative).

## Failed / revised
- Lazy fence (raise packhdr2 at the first format 2 publication) broke the G1 invariant
  `format-stable-under-maintenance`; replaced by creation-time + explicit migration fence (D52-D2).

## Qualification debt
Final lanes all PASS (README). Two flakes stay pre-existing (FB03 hook, namespace checkpoint). Old-binary tests pin ZEROS3_PACK_FORMAT=1 (as they pin DF40 forms);
format 2 old-build refusal has its own test. No index-rebuild production command (D52-I6).

## Next discriminating experiments
1. D52-I1 index v3 + locator generation row v3: st_blocks and open time on synth 100k and h52 families.
2. D52-I3 inline single-chunk manifest row with independent proof: bytes/object on H52-json and npm-like cohorts.
3. D52-I2 format 2 segments with the P1C SIGKILL matrix.
DF53 (algorithmic cost map) and DF54 (integrated comparison) should measure on format 2 stores.
