# LR916: price first-window streaming versus already-pipelined sync

Follow-up to LR743, not a repeat of its real 32/128/512-width
test. Read [ParaSync](https://www.usenix.org/system/files/fast26-zhang-zhihao-parasync.pdf)
§§3.1–3.3, [SkySync](https://www.usenix.org/system/files/fast26-zhang-zhihao.pdf)
§§3.1–3.3, and the [XET revision 06 draft](https://datatracker.ietf.org/doc/html/draft-denis-xet-06)
§§10–11, dated Dec 14, 2026 and not a standard. ParaSync overlaps
matching and byte reconstruction; SkySync reuses checksums only
where semantics match; XET separates local-session reuse from
remote discovery and places commit after upload. None addresses
ZeroS3's exact partial-failure/accounting semantics.

Run `node model.mjs` for a deterministic **synthetic timing envelope**.
Keep the same four requests, same payload service and commit rules;
model 1/10/50 windows and up to two ready nonempty waves. Existing
stock overlap already removes most potential steady-state gain.
The cold RTT scenario improves first commit from 305 to 233
model-ms, but 50-window total is 9076→9004. A last-wave-only
source gains nothing. The serialized link stress goes in the
opposite direction (cold 50-window 13,780). These are assumptions,
not native speed or a storage claim.

Do not implement a default wave scheduler. A future probe needs
measured negotiation/upload slices, independent and shared links,
the same pack frame count, and exact early-placement and fallback
accounting. A late negotiation failure after an early upload
requires separate CAS-lifetime/cleanup proof. Test low-complexity
metadata reuse before introducing a second in-window pipeline.
