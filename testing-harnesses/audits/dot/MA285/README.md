# MA285: reduce transient allocation in backup-inventory walks

**EFFECTIVE for wide inventories, no file-proof change.** Inventory rows already reside in a buffered read. Split digest and size fields as bytes, validate canonical nonnegative decimal with one integer pass, and copy only the path string that can outlive the buffer. Path validation checks separators and the same ASCII and component rules in one allocation-free walk. The input is still hashed in full; the same path ordering, digest checks, reported sizes, callback sequence and errors remain.

| Warm file parse, 65,536 rows | Heap per parse, old → new | Median new wall / stock A/A |
|---|---:|---:|
| Short path, mixed file/directory | 8.00 → 1.11 MB | .705× / 1.002× |
| Long nested path, mixed | 42.64 → 11.60 MB | .596× / .948× |
| Directory-only | 2.69 → 1.11 MB | .704× / .968× |

The first composition still allocated a transient string for a borrowed long path and another while validating the 64-byte digest. Path-only beat it on long paths (17.47 vs 27.07 MB), so I removed those conversions before selection. The final 11.60 MB long-path result beats both isolated alternatives. The path-only and decimal-only arms are preserved, along with the intermediate variant and its logs.

Six more discovery cells at 128/4,096 rows bound small inputs. The larger controls are file-backed metadata parsing plus SHA, not file content verification, fsync, or backup/restore wall time. Retained-row fixtures compare every owned string beyond repeated buffer fills. Differential coverage includes 150,000 generated path byte sequences, 20,000 numeric tokens, signed integer limits, newline/line-buffer cases, ordering, and digest character forms. No change to permitted paths or actual artifact proof.

The engine still validates the recorded inventory before checking the image, and still checks evidence in the original order. This patch does not skip file reads, reuse unowned buffers in callbacks, change restore or registry behavior, or install a cache. [Reproduction](REPRODUCE.md).
