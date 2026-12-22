# DF132-I3: native one-level reference-page presets (held format prototype)

Independent implementation against DF135 owner 6a8f18084021014b79f5b379c56c77554baa746e. This is the actual native successor to 069's prospective parent page selection experiments, not a standalone compression projection. The prototype extends the pack codec registry with packref2 for bounded one-level independent earlier-page presets. It retains ordinary page hashes, relative program authentication, pack index geometry, publication and recovery fences, and existing packref1 readability. The optional stage is checked for interruption; it is not enabled by default and has no new public switch.

| Actual source cohort | Native pack payload | Prototype payload | New child pages |
|---|---:|---:|---:|
| cert-manager CRDs | 161,049 B | 141,383 B | 16 |
| Prometheus operator CRDs | 381,686 B | 364,346 B | 20 |
| Gateway API CRDs | 292,669 B | 275,660 B | 20 |
| CLDR dates | 1,136,416 B | 1,136,416 B | 0 |

These are actual records chosen, staged and published by native packing. Full chunk and root bytes, independent verification, and restart were checked. The old frozen DF135 executable opened ordinary stores and refused every new-feature cohort; opened CLDR unchanged. The actual cert-manager local snapshot bundle export/import, packed tier move, loopback remote offload, whole/range reads and deep verify passed. Remote whole read fetched one additional anchor (6→7 GETs; 161,049→141,383 bytes). Native process-cut cases before publication and after pack rename passed, including existing object visibility and exact restoration.

**Disposition:** retain the complete tested native prototype, not an accepted default or a cumulative patch. The code establishes feasibility and meaningful storage economics for three independent real CRD collections; locale receives no savings and stage cost is variable (sometimes considerably higher). A remote RTT model and independent future latency holdouts, format migration/compatibility qualification and a better inexpensive anchor screen are still necessary. The held representation should only become ordinary automatic admission if the evidence warrants it. The old format remains unchanged in the default arm. No artificial reduction in proof requirements or memory budget.

Reproduce using the exact DF135 owner, applying prototype.patch and copying the three tests. The real source folders are the same immutable source collection and acquisition records in 065, 069 and 070. Set ZEROS3_REF65_STRUCTURED and ZEROS3_REF72_STRUCTURED to the respective extracted corpus roots, ZEROS3_REF74_OLD to the exact old owner's native executable, and ZEROS3_REF74_LIFECYCLE to certmgr-crd. Go1.27.0. Run the direct four-cohort test and the actual lifecycle plus process-cut tests. Raw logs distinguish initial and final candidates. Timings overlap other compilation and are diagnostic, not performance claims.

Final focused suite passed in both ordinary and actual ZEROS3_G1_RETIRE_ALL=1 modes (DF132, DF135, native lifecycle and process cuts). The exact prototype engine blob is 56b544f96b014d42823a4beb5a958905d9b8974d; prototype SHA-256 5001704e4cf8fbb4e7e17f503b0e9562b4bab2051bedd181817628e86bbcfd0e. It is not a production format proposal yet.
