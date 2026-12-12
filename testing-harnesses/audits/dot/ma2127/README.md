# MA2127: bounded, size-ordered sealed-history verification

Pinned DF81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Give each verifier worker only the scratch size it needs, at most
the previous 1 MiB. Schedule independent verification work by
descending size class, preserving ties. The native journal's
logical/persisted segment order, every SHA/index check, and the
visibility fence before any verified read are unchanged.

Chronological growth alone helped some cases but allocated 48%
more on rising segment sizes (MA2124). Ordering removed that
penalty (MA2125), and real shared opens allocated less in mixed
and rising holdouts (MA2126). The file-cache advice did not
establish cold-device timings. No general startup speed claim.

Qualified engine: `8d3605c4002006ff78a34fe3f25a7008469bde56`.

Six focused and four race groups, 54 signed lifecycle responses,
144 exact release proofs, fresh pinned application and both Linux
architectures passed. Tests cover FIFO ties, stable logical order,
normal/concurrent seal, and reopen.
