# Exact array matcher directional operation counts

Independent extracted-source instrumentation of 2093 candidate and exact incumbent matcher; 27 genuine fixture files from2093 (owner Zarr, actual weather, vectors, model weights), same deterministic insertion positions and bounded sampled query geometry; all source/length choices exact. This is not a complete production compressor execution trace or a CPU benchmark. 
- Owner Zarr small data: prefix calls18,103→7,632, 8-byte comparisons201,605→32,708, chain visits17,966→15,150.
- Actual weather: prefix calls2,518,831→1,100,025, 8-byte comparisons2,565,400→1,142,459; chain visits effectively unchanged. Many short losing matches skipped.
- Actual vector files: 136 prefix calls unchanged, 612,067 chain visits unchanged; no saving in this sampled arm.
- Actual model weights: prefix calls26,868→23,413, 8-byte comparisons same reduction, chain visits712,619 unchanged.

Native2093 exact full frames and independent libzstd normal pass; mixed paired CPU amid host outliers. Structural counts suggest selective weather/structured data opportunity, not universal throughput. Same-source stratified actual compressor panel should price each class with matched pairs and one execution thread, not infer benefit from comparison counts.
