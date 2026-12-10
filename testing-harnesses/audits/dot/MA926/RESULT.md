# MA926: native Git exact whole replay does less lookup and copying
Pristine DF64; 560 measured signed whole responses, all exact size/SHA and observed Git decoder route. Four release-backed 1,024-piece OFS/REF fixtures and one 8-piece large-blob control. Four arms separate validated piece-length use from borrowing a single already-verified compressed slice up to synchronous Write. Multi-piece still copies in order; a separate valid split proof matched exact data in every arm.

| Fixture | Combined CPU ratio | Combined allocated bytes | CPU wins / 7 |
|----|----:|----:|----:|
| Git OFS | .900 | .770 | 6 |
| Git REF | .803 | .778 | 7 |
| libarchive OFS | .891 | .739 | 7 |
| libarchive REF | .910 | .760 | 6 |
| Large full blobs | .835 | .768 | 6 |

Lookup-only CPU varied (.872–1.012 across 1,024-piece cases); the one-piece borrow consistently reduced bytes, including .768 on the large control. No direct proof of physical read changes or resolver CPU. Qualify the exact stack on a standalone DF64 patch with the production source returning owned verified byte slices. Keep all per-piece exact lengths, 64 MiB stream bounds, order, writer outcomes and trailer identity.
