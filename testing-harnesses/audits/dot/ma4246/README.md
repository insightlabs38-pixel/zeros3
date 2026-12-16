# MA4246: the actual Arrow client reverses the thin-footer native gain

Replay PyArrow 26.0.1's observed 64 KiB + full-footer-body pair
on two exact wide files. Relative to End-64, the 16,376-byte
terminal frame now **adds** 16,392/16,488 stored-source bytes with
parsed reuse off, and 16,392/16,448 with it on. In the matched
DuckDB 2.0.1 lanes from MA4230 it instead saves about 49 KB.
The wider fixture pays another external component and 4 KiB ext4;
the smaller fixture does not.

Both lanes cover 16 exact paired observations as direct ranges and
again as signed requests, full reads, and eight actual layouts.
The thin alignment pays in byte-only two-client blends when roughly
one quarter or more of opens match the newer DuckDB shape. That
comparison omits authenticated source-record costs, payload patterns
and physical footprint; do not promote a default from it. [LR1028](../lr1028/README.md) tests an independent dual-boundary model; the
native joint comparison will count source chunks as well as bytes.
