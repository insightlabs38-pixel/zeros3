# DF179 state

- Status: DF176_COMPLETE DF177_COMPLETE DF178_COMPLETE DF179_COMPLETE DF176_DF177_DF178_DF179_INTEGRATED. Published to research/next by fast-forward.
- Owner token: df179-fb89ea4baa3d. Lease RELEASED at publication, 2026-12-24T23:52:50Z; renewal stopped.
- Baseline pin: research/next 6aa24f0474e6dbc7a7305a7be34dfd2f2dc9a2b2 (DF172_COMPLETE DF173_COMPLETE DF174_COMPLETE DF175_COMPLETE
  DF172_DF173_DF174_DF175_INTEGRATED, all leases released), engine blob f08b0fa83e115777a385549fbd483caec238d328.
- Predecessor slot DF175: COMPLETE, released, published at the pin. No recovery needed.
- Built (zeros3.go 16zj; tests zeros3_df179*_test.go; docs/OPERATIONS.md "Captures"): `capture`, /_zeros3/v1/capture, /_zeros3/v1/root/snapshot,
  `transfer -snapshot`, resumable exports; a mount no longer deletes the generation it began with (defect of the pin).
- Section number 16zj is this part's; no store feature, format or pack codec was taken.
- Merged, each READY on that pin with its lease released: DF176 7bdca05b, DF177 ae226f0b, DF178 6a4ce5a3.
- Source: 5f21f0edb063fc5b709ddac337f527a8a7f55560, engine blob 63c6aa212c9b0c1e1787db09a326f83eff832246; the commit after it holds only this report.
- Gates (raw/gate.txt): fast, then authority, one start each on that commit; both passed, 0 failing.
- Taken by this group: sections 16zg-16zj; store feature volnotes, volume root version 3; commands image, stream, capture; /_zeros3/v1/{ranges,checkpoint,capture,root/snapshot}; bucket names tree-UUID[-GEN].
- Published defects of the pin that this group fixed: appends that store a chunk under a wrong digest (DF177; stores need `verify -deep`), a writable mount that deletes the generation it began with (DF179).
- For the next group: 305 of 3395 tests have no recorded cost, 9.0% against fast's limit of 10%.
- Nothing pending.
