# MA2949 · A reusable legacy input buffer cuts migration allocations

On exact MA2948, reuse one temporary buffer while reading individual
legacy record files. Each output frame owns its payload before the
next read. Do not retain a backing allocation above 256 KiB. This
does not remove the upfront validation or the full frame list.

| Native ext4 shape | Median allocated bytes | Paired reduction |
|---|---:|---:|
| Compact | 70.16 MB → 61.32 MB | 12.6% (7/7 lower) |
| Many-piece | 78.98 MB → 71.48 MB | 9.5% (7/7 lower) |

Seven paired runs preserved exact reports, authority group bytes,
final file blocks and 96 signed ranges. CPU and wall results were
mixed on many-piece, so this is an allocation finding, not a
general speed claim. MA2951 qualifies the clean change, buffer
ownership, restart and normal/race/build controls.
Replay: `bash ma2949/run.sh`.
