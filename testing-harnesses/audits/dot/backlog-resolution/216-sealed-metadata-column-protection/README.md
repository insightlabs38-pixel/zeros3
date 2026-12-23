# 216: coded immutable captured metadata envelope

**Held strong reference prototype for DF141 metadata protection and F47 coded backup, not a live native protection format.** Exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d and engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Existing native protection sets prove pack layouts and identities. They cannot be directly fed arbitrary metadata. This reference uses only the existing GF/RS arithmetic, a separately SHA-256-bound exact metadata envelope and independently recorded and verified SHA of each column. It does not call or weaken the pack proof.

Actual owned local stores of1024/4096 keys, segment-enabled and loose-manifest profiles. Two native journal seals and two actual snapshots per store. Freeze source by closing it, collect selected sealed segment/descriptor, snapshot descriptors and loose manifest files if present; envelope includes file names, lengths, SHA and exact bytes. Encode 4+2 columns and three replicated descriptor files. Compare actual disk allocation for three separate full metadata copies (three times measured source file allocation), three packed exact envelope copies, and actual six coded files plus three descriptors. Other store data including remaining mutable metadata unchanged and not claimed protected.

| Profile | Keys | Selected files | Raw bytes | Three individual-file allocation | Three packed allocation | Coded allocation |
|---|---:|---:|---:|---:|---:|---:|
| segment | 1024 | 5 | 446938 | 1388544 | 1351680 | 700416 |
| segment | 4096 | 5 | 1787953 | 5406720 | 5369856 | 2715648 |
| loose | 1024 | 1029 | 534285 | 13971456 | 1867776 | 946176 |
| loose | 4096 | 4101 | 2137053 | 55738368 | 7458816 | 3747840 |

Coded allocation reduces the already packed three-copy baseline roughly 48–50%; the much larger loose-file savings are mainly from packing metadata, not a free erasure-coding improvement. All 60 two-column omissions reconstruct exact envelope bytes and every file SHA after verifying surviving columns. Three representative failure cases per profile/count (two data, data+parity, two parity) recover a complete owned local store using exact reconstructed selected files and all other source files unchanged. All 12 reopen/deep verifications and actual retained snapshot sample reads pass. Encode 0.28–3.10ms measured locally; no data-center availability or hardware throughput claim.

Next engineering question: bind such immutable envelopes into an existing consistent backup capture, durable independent metadata/catalog roots, lifetime and actual failure domains. Do not use a live mutable descriptor as standalone immutable authority. A full backup protection claim would need all remaining metadata and data closure plus actual lifecycle; this experiment covers only selected metadata of a frozen capture.

Reproduce on exact owner source and supplied native test + ordinary put helper; run TestBacklogMetadata216Columns. Raw actual allocation, per-omission receipts and native reopen logs retained. No native format or ownership changes.
