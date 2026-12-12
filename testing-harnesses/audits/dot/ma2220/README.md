# MA2220: Identify manifest-protected packs without a full locator scan

Both arms use the clean MA2218 offload planner. The candidate directly resolves the already-verified manifest digest table against the current pack snapshot when no graph-backed live set is involved. It keeps the current primary-location, open-pack and dictionary exclusions. Results: 36 exact dry plans, protected ID sets, and ordered cohort groups across fixture classes.

On the inline-manifest fixture, both kept the same metadata pack and planned the same seven data packs. Paired wall 0.863× (5/9 improved), allocations 0.996×. On external-file manifests, both kept zero metadata packs and planned 48 data packs; wall 0.938× (8/9), allocations 0.980×. The wall-time effect is small/noisy; test persisted runs and density dependence before any product patch.
