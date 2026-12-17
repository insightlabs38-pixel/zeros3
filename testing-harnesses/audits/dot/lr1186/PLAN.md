# LR1186: actual peer description compressibility without a wire change

Server CPU savings are established on one native batch, but transmission
might dominate a genuinely slow peer link. Recover the exact v1 and v3
signed HTTP description bytes from real ext4 stores. Compare objects
with repeated versus distinct chunks; repeated digest names can bias a
compression result. Bound the distinct fixture to 64 MiB to keep disk
capacity available. Try stdlib gzip Huffman-only, fastest, and default
levels with reused writers; check exact decompressed SHA/bytes. Report
geometry and serial encode/decode separately. Translate to modeled link
break-even rates only, not measured WAN latency or recommendations.
Do not change negotiation, framing, Content-Encoding, or production code.

This exploratory run extracts the minimum peer fixture helpers from the
immutable owner, not the whole root test suite. This is not a substitute
for producer qualification, crash, authority, or dual-arch gates.

Future signed transport validation must account for transparent HTTP
decompression: the receiver can lose the useful declared plaintext
length, reintroducing chunk growth and a final copy. Include independent
controls for body size, CPU and the cost of that reader shape before
concluding that a bandwidth reduction buys time or memory.
