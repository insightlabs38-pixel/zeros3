# Actual external Blosc1 writer interoperability reference

Pure reference writer for ordinary valid source arrays, explicit nonsplit blocks, bounded per-block byte/bit transform, legal raw-block or whole-buffer memcpy fallback; compression via external NumCodecs LZ4 or Python Zstandard, not native engine and no native performance claim. Actual 2099 producer five Blosc weather arrays, original v2 metadata unchanged, every replacement chunk independently decoded byte-identically by NumCodecs and every resulting array opened by actual zarr-python3.5 with identical NumPy logical SHA. 204 real chunks total plus 24 ordinary incompressible/zero/repeated/tail controls, all exact.
- Bit-aligned Zstd80 chunks, bytes178052→180596 (1.014x).
- LZ4 shuffle60 chunks159370→153458 (.963x).
- Multi-block LZ4 two chunks141389→141441 (1.0004x).
- Small unaligned Zstd60 chunks147238→150328 (1.021x).
- Multi-block Zstd two chunks170555→171585 (1.006x).
This gives direct evidence that a simple standard no-split writer can preserve actual interoperability with modest measured size change on these particular arrays. The native engine has raw LZ4 and Zstd primitives; a subsequent native writer must use those, be independently decoded by external readers, qualify broader input geometry and rate/storage economics, and not claim these external library timings. Prioritize correct native metadata semantics and full read/write validation. No new dependency in production.
