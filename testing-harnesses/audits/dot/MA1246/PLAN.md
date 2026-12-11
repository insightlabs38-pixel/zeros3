# MA1246: small signed upload without a payload-sized part buffer

The multipart candidate does not answer the common <=16 MiB path.
On three real archive-derived native pack payload sizes, compare
stock single-PUT loading of every byte into a fresh slice against
an immutable fixed-length extent read using the same exact signed
SHA and native loopback origin. Match source read counts, request
count and signed HEAD/full readback. Attribute total allocations
only to the loopback process, and do not change upload retries or a
production path.
