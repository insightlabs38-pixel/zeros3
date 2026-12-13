# Price a duplicate CRC pass without changing verification

A verified CRC32C frame encloses body bytes and a little-endian
CRC32C for those bytes. For a fixed checked frame header and length,
a valid complete nested checksum has a fixed residue under the
same polynomial. Quantify the checksum-only upper bound on intact
native records, in isolation. Keep all actual production checks,
format, I/O and parsing completely unchanged.

Use frozen short pins, libarchive and the large real pin history.
Require all equivalent results, including direct fallback on large
payloads, and disclose table initialization cost. Do not infer a
whole-verifier win from a checksum-only speed ratio. If possible
savings are small relative to whole native timing, do not complicate
the production verifier.
