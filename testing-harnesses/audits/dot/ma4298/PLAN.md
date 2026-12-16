# MA4298: quantify retained root-cache memory, not just offset bytes

MA4290 halves eligible offset-table words but loses its isolated
lookup timing. Test actual retained heap in the unchanged production
repReadCache budget and in a hold-all cache, with shared wire inputs,
the same cache admission charge, and controlled GC before/after.
Compare a real hash-pinned opaque Parquet root (small descriptor
arrays) to deliberately descriptor-heavy root profiles with 32–8192
refs per descriptor. Distinguish real fixture shape from modeled
root populations; this is not a signed service timing or payload test.

Use the same MA4290 engine for packed and the old dense offsets,
forcing the old derived index on copied parsed roots, never changing
descriptor wire, authenticated member identity, or root signature.
Assert identical root admission/residence and cache checks. Its
measured heap, not the 6× serialized approximation, determines
whether saving index words matters enough to warrant more work.

The compiler requires the self-embedded source as an ordinary file.
Use the byte-identical verified MA4290 engine copied to the test
package, not a local symlink. The first attempt did not reach tests.
