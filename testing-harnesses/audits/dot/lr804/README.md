# LR804: Materialized final layouts and ext4 block accounting

Write both planned final layouts with ZeroS3's native pack builder,
verify every pack, publish into fresh stores, reopen, and independently
rehash retained streams. Each of the six measured pack-file lengths
exactly matches LR803's physical-price model. Same 4 MiB targets and
known-pin arrival schedule in both arms; no time or additional storage
is credited for simulated earlier rewrites.

| Representation | FIFO → role-separated allocated bytes | Packs | Root pack touches |
|---|---:|---:|---:|
| curl decompressed tar | 15,511,552 → 14,065,664 (−9.3%) | 4 → 7 | 10 → 10 |
| libarchive saved gzip | 27,660,288 → 26,734,592 (−3.3%) | 7 → 9 | 9 → 9 |
| libarchive file tree | 16,097,280 → 16,818,176 (+4.5%) | 4 → 6 | 11 → 14 |

The measured ext4 quantity is allocated **pack-file** blocks, not
whole namespace overhead. Each comparison preserves three archives
or, in the tree lane, all 4,803 individual surviving file payloads.
Earlier rewrite bytes remain modeled. This validates terminal layouts,
not an actual ingest/expiry/prune sequence or remote latency.

Inspired by [DisCoGC, FAST '26](https://www.usenix.org/system/files/fast26-bian.pdf),
an observational check also counts wholly dead 4 KiB blocks inside
record-body runs. It found 1,441,792 B in FIFO curl and 749,568 B
in the role-separated libarchive tree, but this is an optimistic
extent ceiling, not a reclaim operation. ZeroS3's pack content
digest and record validation still cover those bytes. No holes were
punched and no format/default change is recommended.
