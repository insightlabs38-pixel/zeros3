# DF133: beyond the mission
- Whole reads could check the manifest's chunk digests in parallel instead of one sequential object digest. It would lift the 1 GB/s bound for every representation.
- Bundles and revert could carry authority closures instead of expanded bytes (engine-wide; F43 noted it).
- A small producer library (NumPy, Go) that emits the recipe beside each array it writes; adoption depends on it more than on the engine.
- Per-element-seekable distributions (inverse-CDF normals from a counter) would extend `random`, once some producer fixes their bytes.
