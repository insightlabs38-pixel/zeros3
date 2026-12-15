# MA3882: small CAR clips no longer assemble most of a block
Exact ordinary/race on native CAR1, CAR2, unchanged TAR, and explicit
CID, varint and payload boundary witnesses. All selected stored payload is
still read through the existing fully verified payload fetch; only the
buffer handed to the section writer is shortened to the requested bytes.

In the clustered repeated 16 KiB result (128 reads) with one verified
extent already enabled, CAR1 allocated 10.66→5.42 MB and CAR2
10.74→5.50 MB. Both had identical 36,935 logical source bytes across
the clip comparison. CAR1 isolated replay timing median was
1.76→0.87 ms and CAR2 2.73→1.27 ms; this is not signed service timing.
One small CAR1 read allocated 127→90 KB with identical source read.
Scattered clips also save output allocation but still fetch more
than stock; near-whole and TAR allocated the same within noise.

MA3900 isolates the tested clip-only path inside existing native CAR
replay and adds public signed and writer-call/error controls. The
MA3858 cross-call reuse and structural base routing are not part of
that clean qualification.
