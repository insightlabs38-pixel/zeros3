# MA457: select only the four-byte candidate gate
Source after the inner sequence verifier, value reader, predefined FSE and previous graph/replay diffs: SHA-256 `d5b45e65c5db044a7a024a3bda898152311483945aa7674e0f1a837054070871`. The gate still enumerates exactly the same four-byte prefix candidates before proving the true selected match. [Archive tests](README.md) and the [independent executable holdout](HOLDOUT.md) advance it; neither the XOR kernel nor new representations are included.

- The ten focused native tests passed (135.464s): eight preexisting restart fixtures, store seek and range proof, producer identity, structured bounds, and the audit cases. Eight native model fingerprints still match the original stock unit/checkpoint bytes.
- The repeated race suite passed (49.162s): model and Huffman replays, normal concurrent predefined tables, and five short native seek fixtures. Three long native reach fixtures ran uninstrumented in this composition; the earlier value/eager pair passed them under race. The narrowly scoped test-only overlay is in raw/audit-race-scope.patch and not part of the selected chain.
- Vet and the standalone single-file build passed. Carry the exact [overlay order](../reproduce/DF49_CHAIN.tsv), not a speculative timing estimate.

No storage change, no service latency claim, and no writes outside the audit branch.
