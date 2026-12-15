# MA3900: independent clean CAR small-clip assembly
MA3882 priced a direct small-partial CAR output allocation reduction at
unchanged logical fetch. Isolate it inside the existing CAR range replay
only; no authority routing, cross-call reuse, memo or locator changes.
Keep a single writer call per selected section and original writer-error
propagation. Leave whole/over-4KiB clips on the old path. Check canonical
varint/CID/payload boundaries, exact public direct and signed replay,
producer, race, both Linux and exact forward/inverse.
