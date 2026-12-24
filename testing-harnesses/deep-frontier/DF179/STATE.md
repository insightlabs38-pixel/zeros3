# DF179 state

- Status: ACTIVE (integrator/publisher of DF176-DF179)
- Owner token: df179-fb89ea4baa3d. Lease until 2026-12-25T02:28:29Z.
- Baseline pin: research/next 6aa24f0474e6dbc7a7305a7be34dfd2f2dc9a2b2 (DF172_COMPLETE DF173_COMPLETE DF174_COMPLETE DF175_COMPLETE
  DF172_DF173_DF174_DF175_INTEGRATED, all leases released), engine blob f08b0fa83e115777a385549fbd483caec238d328.
- Predecessor slot DF175: COMPLETE, released, published at the pin. No recovery needed.
- Built (zeros3.go 16zj; tests zeros3_df179*_test.go; docs/OPERATIONS.md "Captures"): `capture`, /_zeros3/v1/capture, /_zeros3/v1/root/snapshot,
  `transfer -snapshot`, resumable exports; a mount no longer deletes the generation it began with (defect of the pin).
- Section number 16zj is this part's; no store feature, format or pack codec was taken.
- Merged: DF176 7bdca05b, DF177 ae226f0b, DF178 6a4ce5a3. Sections 16zg, 16zh, 16zi, 16zj in this order. Group fixture zeros3_df179_group_test.go. Source map, producer stamp and 43 costs regenerated.
- The commit that adds this line is the frozen candidate. Remaining: scripts/validate.sh fast, then authority, once each; receipts in raw/gate.txt; publish by fast-forward.
