# MA2692: read validated binary manifest digests directly

Add-on to the MA2683 engine, independent of the stored/export experiments.
For both binary encodings, use the existing validated rows rather than
building a digest-string roster to decode it again. Format, UUID, record
digest, lengths, counts and canonical decoder checks remain in effect.
JSON keeps the existing path. No format or producer changes.

24,576 occurrences per run, medians over five repetitions:

| Mode | Exact original reader | Direct binary rows |
|---|---:|---:|
| JSON control | 13.89 ms / 9.47 MB | 11.85 ms / 9.47 MB |
| Binary | 6.55 ms / 7.91 MB | 2.68 ms / 5.74 MB |
| Compact | 5.69 ms / 7.91 MB | 2.62 ms / 5.74 MB |

The JSON result reflects the pre-existing MA2683 behavior, not this
change. These are isolated manifest scans, not full bundle throughput.
Five focused and five race checks passed, including exact wide ordering,
real curl records, canonical export and packed/loose import lifecycle.
