# 1211 — native typed volume reader with a private verified remote provider

Test-only source fallback at the existing bundleView.chunk boundary. Obtain the actual owned captured volume's typed immutable root from existing signed native capture/root reads and renewable hold; require exact member commitment. The ordinary native VolumeOpenReader traverses its own verified map/overlay and length checks, while the private provider uses only healthy existing authenticated digest fetches for actually referenced data and independently verifies each whole digest. Scratch read-only bundle view, no destination publication, no protocol change. Actual 32 MiB sparse volume, 64 real 64 KiB source extents with allocated zeros and holes; 64 selected exact reads with repeat and sparse controls, full native exact 32 MiB image, 0/8ms shape and a bounded 2 MiB reference cache. This is evidence for potential direct typed remote provider, not an existing remote capture mount or production default.


Exact original historical artifact sha256: a4432d5c09edbd24ae0062e51dd29972e3dc18aac3cc841739ba80448ff69778. Independent study or checkpoint; not a cumulative patch.
