# MA3828: clean bounded executable read scratch on wide requests
MA3800 found the meaningful memory savings on whole and wide reads.
The small PE timing was mixed with a weaker candidate median, while
allocations did not drop on either sparse lane. Keep the small request
path from opting into owned scratch; delay reservation until a wide
request first needs it. Share only the caller-local slice, reuse without
copy, and preserve the legacy read, verification, and Write geometry.
Use exact existing region and failure/race controls, normal versioned
mode and exact producer, both Linux builds, forward and inverse.
No decoded cache, persistent change, smaller cap, or allocator pool.
