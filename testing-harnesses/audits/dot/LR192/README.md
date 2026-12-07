# LR192: Byte accounting for a complete raw staged-pack proof

**Design evidence only.** On a private finalized raw stage, the validated ledger plus the payload checks already determines every pack byte. Header: fixed magic, version and reserved zero bytes. Index: complete 52-byte canonical rows, exact expected values, common reserved checks, duplicate refusal and complete index CRC. Footer: fixed framing, validated count/offset, expected writer body digest, exact index CRC and footer CRC. Payload region: every record header compared and every raw payload SHA-256 checked. By construction the raw writer's expected metadata has no other discretionary bytes; this is not an argument that CRC substitutes for SHA-256.

Finalized/stable bytes under writer ownership are an explicit premise. A second observation does not freeze the file during or after verification. Do not transfer this reasoning to concurrently writable inputs, stale proof reuse, compressed records, lost durability ordering or comparisons with a caller-supplied independent encoded index buffer. The borrowed-buffer comparison is still a separately specified obligation.

| Generated native raw fixture | Old → single-proof read bytes | Reread saved |
|---|---:|---:|
| 1,024 tiny records | 250,016 → 196,688 | 21.33% |
| 65,536 small records | 20,247,100 → 16,839,148 | 16.83% |
| 40,000 small records | 13,617,933 → 11,537,853 | 15.27% |
| 227 large raw records | 14,944,069 → 14,932,185 | 0.080% |

The mixed cold-codec control is ineligible. Counts are reads requested by the proof, not physical I/O or whole PUT latency. Removing one complete metadata read on the 65,536-row fixture also avoids 105 second index windows plus the two fixed framing reads. Use paired actual staging/publication timings and known-fault tests before choosing an engine patch.

Run proof_budget.py with the generated MA198 small pack, MA344 signed pack, MA210 40,000-row pack and MA218 hot/cold packs in that order. The model reconstructs exact old physical account from read-only row geometry; paths are intentionally not part of evidence. [Primary sources](SOURCES.md).
