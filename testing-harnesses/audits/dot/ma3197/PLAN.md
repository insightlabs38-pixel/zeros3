# MA3197 · Feed compact tiny cache frames into real optimizer reads

LR873 measured a physically compact exact tiny-frame layout. Check
the actual optimizer with those D/E entries kept only in a shadow
container outside its production cache directory, while other kinds
stay loose. Compare unmodified loose hits before/after in balanced
order on real curl, CMake and libarchive scopes. Preserve cache
CRC and bounded decompress, per-scope decisions and native hit
counts; track actual packed hits, file block savings and graph
allocation. The shadow reader is test-only: this does not implement
publish, eviction, expiry or a default cache format. Time excludes
construction and indexes initialized before graph generation.
