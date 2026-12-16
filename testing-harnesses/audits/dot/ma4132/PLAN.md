# MA4132: independent Go frame codec, actual ext4 and read demand

LR978's best byte prediction uses custom independently built Huffman
tables but did not run Go's encoder or charge physical reads. Independently
test raw/byte-plane Go DEFLATE (with DF110 Huffman retry and saving floor) against exponent + sign/fraction DEFLATE
and the same split with stdlib HuffmanOnly for the exponents.
Each has same-width frames, raw fallback, authenticated raw frame digest
and a loaded 48-byte entry table. Compare 16/64/256 KiB on three pinned
last-checkpoint slices per family, actual per-file allocated bytes and
verified 4/128/512 KiB or whole requests. This is a prototype and the
incumbent is Go DEFLATE, not the ZeroS3 optimizer or network. Do not claim
a production format or latency win. Contrast same-width and best-width
size in each result; index read cost is stated separately.
