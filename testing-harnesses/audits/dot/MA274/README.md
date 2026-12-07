# MA274 complete: smaller native segments help only when lifetimes align

**PROMISING operating boundary, default unchanged.** This uses the existing segment rollover knob, not MA272's larger manifest cutoff. On the selected MA271 source and normal 64 KiB manifest admission, 320 then 405 unique 48–76 KiB bodies used actual staged segment ingest and durable root commits. Compared 1/4/32 MiB target sizes with true delete → history prune → offline GC → optional raw repack → reopen. Source fixture and body sample seeds differ across runs.

| Held-out survival pattern (81 of 405) | 1 MiB after ordinary GC | 32 MiB after ordinary GC | 1 / 32 MiB repack writes |
|---|---:|---:|---:|
| Survivors last in write order | 5.26 MB | 25.91 MB | 0 / 5.19 MB |
| Survivors interleaved | 25.99 MB | 25.91 MB | 5.17 / 5.17 MB |
| Grouped, 13 swapped pairs | 19.44 MB | 25.91 MB | 1.50 / 5.22 MB |

All-live 1 MiB target made 24 files rather than one, at ~0.3% additional physical blocks. With clean alignment smaller groups allowed GC to remove entire dead packs without copying live data. Interleaving erased the advantage. Under misalignment the small target rewrote less but still retained 5.69 MB after repack versus 5.22 MB with the 32 MiB target and the same 60% policy. Final cost axes matter, not a universal optimum.

Both acquisitions verify exactly one 4 KiB range from every survivor (1,113 checks), object digest identity, closed-store reopen, and deep Verify. File totals cover storage bodies only. The existing knob can help a highly lifecycle-aligned workload, but no policy or default change follows from these controlled cohorts.
