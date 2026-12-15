# MA3730: exact checkpoint eviction controls

Copied the actual 600,499-byte sealed checkpoint with SHA-256 recorded
in the receipt. Three rounds agreed: pread was warm with no hint
(147/147 resident; zero device read bytes). Plain POSIX hints on readonly
and writable descriptors, raw Linux amd64 syscall and a second process
all evicted 147/147 pages. The next read recorded 602,112 device bytes
while the SHA-256 stayed exact.

A touched live mapping of the same clone made DONTNEED leave all 147
pages resident and the next read remained warm. This reproduces a
mechanism for a failed hint, but does not show the engine held such a
mapping. The standalone control does not override MA3716's measured live
residency; MA3732 checks the actual adopted descriptor and mapping state.
