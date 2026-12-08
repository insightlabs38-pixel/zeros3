# MA699: killed ballast staging can strand the emergency reserve

Confirmed on exact closed DF55 code with hooks only at native ballast call boundaries. Five actual writer SIGKILL cases on owned ext4; every fresh store reopen could read an unrelated native object byte-for-byte. Capacity reporting is deliberately injected at 128 KiB, with actual charged bytes independently checked by st_blocks. No host disk was filled, and this is not a physical power-loss claim.

| Writer cutoff | True remaining charged staging before maintenance | True remaining after ordinary pressured maintenance |
|---|---:|---:|
| First 64 KiB write | 65,536 B | 65,536 B |
| After all stock writes | 2,097,152 B | 2,097,152 B |
| After actual file fsync, before rename | 2,097,152 B | 2,097,152 B |
| After rename | 0 staging; 2,097,152 B named reserve | 0 B |
| After root directory fsync | 0 staging; 2,097,152 B named reserve | 0 B |

The documented purpose of this reserve is helping delete and maintenance recover at near-full capacity. The startup rearm refuses to open the staging file at low space, and current reclaim only removes the final name. The three earlier regimes therefore fail the new reclaim assertion; the stock lifecycle test and both post-rename controls pass. This leaves reserve space unavailable in an edge case, not evidence of object loss. Candidate MA700 takes a live-writer inode lease and makes abandoned staging reclaimable without allocating another filesystem record; qualified result pending.
