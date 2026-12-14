# MA3043 · Integrate the qualified delta-base improvement only

Recover the exact MA3039, MA3033 and MA3040 source blobs from clean
patches against the same DF92/93 owner. Compose only the shared-base
callback and verified store reads from MA3040, preserving MA3039's sparse
selection and both incoming-manifest paths. Refuse to start without
MA3040's normal/race, portable restore, and build results. Re-run the
preferred portfolio's normal and race suites with corrupt packed/inline
base controls and the canonical full/delta restore, then both builds.
