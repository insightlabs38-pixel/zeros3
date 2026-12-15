# MA4046: right-size the native DEX parser read window

MA4028 attributed roughly one MiB per 14.8 KB DEX decode to
the first repDXrd window allocation. Cap that allocation at
min(file size, original 1 MiB) without changing the requested
range, window fallback, copy/alias contract, or hash semantics.
Use exact actual DEX components in MGS1, multiple rotated
ordinary pairs, and race. Check underlying read offsets/counts
on small and large bounded ReaderAt controls; a large object,
including a short read near its end, must not change behavior.
No file format, layout, or claimed storage size change.
