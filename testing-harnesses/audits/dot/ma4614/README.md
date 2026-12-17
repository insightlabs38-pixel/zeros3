# MA4614: true ext4 allocated blocks for native repair manifests

1,024 actual binary manifests in each shape, using durable loose
writes and a genuine native pack. Every packed record's bytes, codec,
length and SHA matched the loose representation in ordinary and race.
The fixture root was created directly under a verified ext4 mount.

| Shape | Loose allocated | Packed allocated | Overlap |
|---|---:|---:|---:|
| Four chunk refs | 4,194,304 B | 389,120 B | 4,583,424 B |
| 128 chunk refs | 8,388,608 B | 4,964,352 B | 13,352,960 B |

This counts regular-file allocated blocks, not inode or directory
metadata or device write amplification. Out-of-place packing has a
real overlap cost, especially for wide records. This is not a patch
to the repair path: casual packing would break callers that still
depend on loose manifest paths. Next control: physical survivor tail.
