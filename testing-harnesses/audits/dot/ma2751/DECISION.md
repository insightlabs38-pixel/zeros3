# Exact group seal bytes, one buffer

Build the existing grouped seal header, payload, CRC and trailer in
one buffer. Capacity bound uses the last valid data end, but no
validity or file ordering assumptions change: compare with the
extracted exact incumbent encoder. Vary tiny and wide groups,
mixed kinds, offsets above 32 bits and an empty group. The
microbenchmark excludes fsync, recovery, index loading and S3.
Only proceed to native B9 sealing if byte identity and a clear
allocation improvement hold; no format change or mixed-version migration.
