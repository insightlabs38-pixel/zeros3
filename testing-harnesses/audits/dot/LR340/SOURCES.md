# Primary sources
All four proceedings PDFs were accessible in full; PAPERS.sha256 pins retrieved editions. They are not reproduced here.

- Tu et al., [Mirror-Optimized Storage Tiering](https://www.usenix.org/system/files/fast26-tu.pdf), FAST 2026, §§3.2.2–3.2.4. Track where rewrites actually happen instead of assuming a clean logical migration. Its mirrored devices and SSD tiering are not our deployment.
- Ha, Lee, Eom & Son, [ScaleLFS](https://www.usenix.org/system/files/fast25-ha.pdf), FAST 2025, §§4.5–4.7. Victim grouping and the handling of still-live pages have separate costs; our experiment only prices the simpler user-space retention and copying effects.
- Oh, Kim, Han, Kim, Lee & Noh, [MiDAS](https://www.usenix.org/system/files/fast24-oh.pdf), FAST 2024, §§3–4.5. Similar invalidation times matter more than physical clustering alone; our kind-only arrangement is a falsifiable proxy, not the paper's adaptive classifier.
- Yang, Yue & Vinayak, [Segcache](https://www.usenix.org/system/files/nsdi21-yang.pdf), NSDI 2021, §§2.1–3. Segment-level expiry can avoid object-by-object work when lifetimes really align. It is an in-memory cache with TTLs, not persistent optimizer results.
