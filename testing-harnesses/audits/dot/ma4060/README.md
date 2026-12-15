# MA4060: qualified small-file DEX reader window

Forward and inverse patch against untouched DF110/111 at
aad58753eed8bee18da5e77d9fccb7a55d18a853. The reader allocates
min(file length, 1 MiB) but keeps the same authenticated ReaderAt
offsets and lengths, reuse, and EOF behavior. Both actual DEX streams
match, including 4,095-byte and >1 MiB geometry controls. Five receipts
each under ordinary/race, shared managed lifecycle, producer identity,
both Linux builds and byte-exact reverse. This qualifies the isolated
patch; [MA4046](../ma4046/RESULTS.md) separately measured allocation/
elapsed on the two public DEX specimens, not on CLR or larger files.
