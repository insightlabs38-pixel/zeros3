# MA4206: live siblings keep the same physical record union

Each two-root graph is expanded through its actual virtual descriptor
to accounted CAS digests and logical record payload lengths. This also
reconciles MA4192's earlier zero of a narrower logical role intersection:
it did not prove zero overlap of the physical record IDs.

| Family | Shared records before→after | Shared payload bytes before→after | Unique payload union before→after |
|---|---:|---:|---:|
| OLMo | 28→2 | 1,573,528→232 | 4,721,662→4,721,449 |
| Pythia | 21→2 | 1,573,528→232 | 4,721,662→4,721,449 |
| Smol | 32→2 | 1,571,228→236 | 4,714,754→4,714,541 |

The latest representation becomes shallower (2→1) while the sibling
stays signed-readable. It consumes 49–53% fewer encoded source bytes
for the six directly measured ranges. Despite rewriting away roughly
1.57 MB of sharing, each union loses only 213 bytes and no ext4 blocks;
all three require 1,576,960 transient allocated bytes at publication.
These are root-pair payload lengths and observed block allocations, not
the compressed size of each record or filesystem write bytes. A
retained sibling must be charged at the root union, not by summing
each manifest's own savings. Keep the storage-only recommendation held.
