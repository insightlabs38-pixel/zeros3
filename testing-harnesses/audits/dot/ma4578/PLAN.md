# MA4578: measure scratch on a real managed store with few data packs
MA4564's 389-file artifact exposes the per-file allocation. The upstream
240 MB Go-artifact example had only 44 files, so the same percentage is
not a fair deployment claim. Use a genuine mixed local/offloaded
ZeroS3 store with actual Go distribution source objects, verified remote
backup, quiet linked generation and verified reader restore. Measure
allocations and remote proof bytes separately; compare stock and the
already qualified MA4564 exact patch.
