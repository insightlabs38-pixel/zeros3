# MA1145: standalone bounded root read

**Qualified independently** on closed DF67/68 `12935983542a73d42cc53c696f36db25150b46e1`. The patch does not include sparse offsets, cache admission policy, FIFO, or the speculative fused parser. Apply at zero fuzz and verify the exact source receipt.

- Reuses the file stat already taken. For 4 KiB–4 MiB roots, reserve the known size plus one byte and use the unchanged hard limit if a file grows. Short reads and terminal errors retain the incumbent behavior; parser/checksum and root identity are unchanged.
- 72 exact packed signed range responses and three whole objects passed in each of ordinary and race; bounded-read tests, both strict producer checks, no fallback, deep Verify, and byte-exact patch reapplication passed. Producer key block is identical to the incumbent; only the whole-source stamp refreshed. No plan re-key or object-wire change.
- Earlier paired diagnostic [MA1143](../MA1143/RESULT.md) showed 23–24% fewer transient allocated bytes on the widest cold engine-cache fixture. This qualification is not a new timing measurement or cold-device claim.
