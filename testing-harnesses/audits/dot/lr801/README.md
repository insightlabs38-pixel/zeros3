# LR801: Bound the value of sharing SHA-256 proof work

A duplicate chunk digest does not prove that two logical objects consumed
the same verification read. Compare two objects' ordered scheduled read
IDs, in addition to their expected digest, length and reference count,
before claiming a whole-hash alias. The differential test deliberately
uses two different read IDs for the same digest and refuses to share them.
A separate prefix trie counts hashes that could share state before the
first differing actual read ID. No hashes or reads were skipped here.

| Stock plan, at 1 or 64 MiB | Possible whole-object aliases | SHA-256 input upper bound |
|---|---:|---:|
| Four unmodified CMake/curl release tars | 0 / 4 | 0 of 220.53 MB |
| Constructed distinct keys for identical archive bytes | 4 / 8 | 278.46 of 498.98 MB |
| Two distinct streams with a common CMake prefix | 0 / 2 | 84.08 of 220.51 MB for prefix only |

At zero reuse budget all bounds were zero. The ordinary lane had no
matching individual archive member above the probe's 1 MiB cutoff, so
these rows do not tell us about normal smaller files. Snapshot references
to the same manifest UUID may already be collapsed; the alias control
uses separate manifests, not repeated references to one UUID.

[ParaSync, FAST '26](https://www.usenix.org/system/files/fast26-zhang-zhihao-parasync.pdf)
combines CRC32C values using their algebraic structure. That cannot be
applied to ZeroS3's full SHA-256. A hashed-prefix clone would have to use
the exact byte prefix, and a future prototype would still need to
preserve every independent read, fault and logical-length check.
[Active block hashing, DFRWS APAC 2026](https://www.sciencedirect.com/science/article/pii/S2666281726001502/pdf)
changes the evidence definition to a Merkle commitment over active units;
that is outside this same-format audit. No default change or CPU claim.
