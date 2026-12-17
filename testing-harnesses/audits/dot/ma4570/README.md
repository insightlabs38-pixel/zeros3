# MA4570: raw output proof can certify sliced parity reconstruction

Native pack generation, native authenticated read-index load and a
genuine ZSPAR1 sidecar. With each target's 1 MiB member unavailable,
temporary slices reconstructed 527 exact raw proof blocks. Their
6,821,872 bytes needed 47,753,104 data-helper bytes plus 6,821,872
parity bytes, exactly eight helper bytes per returned byte. Ordinary
and race receipts agreed. An independent wrong output certificate
was refused; no bytes returned on mismatch. Individual proof units
were wholly within one member of the first complete stripe.

This proves a local read-through primitive, not verified partial
parity on its own, entire-pack durability repair, remote performance,
or a new wire version. Helper bytes were only candidates; the
existing authenticated output digest is checked before any return.
Signed ranged sources and the whole-stripe byte control are MA4582.
