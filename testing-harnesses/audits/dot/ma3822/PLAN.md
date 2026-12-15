# MA3822: clean executable publication without whole-body append
MA3794 measured a duplicate allocation when the canonical executable
bytes were copied by append to add the unit table. Emit the two existing
slices to the same temporary-file and digest writer in the existing order.
Keep cleanup, short-write handling, byte size, compression, canonical
identity, placement, and table formats unchanged.
Requalify exact canonical body, component and original SHA on both
real compiler/PE families, the ordinary versioned lifecycle and original
producer stamp, native race controls and both Linux builds. Sign off a
standalone patch and inverse on the untouched DF108/109 source only.
