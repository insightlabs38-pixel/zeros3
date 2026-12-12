# LR667: group exact frame programs before compression
The [RubikFS FAST '26 paper](https://www.usenix.org/system/files/fast26-huang.pdf)
clusters similar data before compression and separates hot from cold portions.
The relevant ZeroS3 analogy is to group the actual **uncompressed delta
programs**, not merely reorder already compressed packed records.

On pinned DF80/81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`, build true
native deltas for four changing members of three releases per curl, nginx and
zstd, verify each reconstructed target, then decode each chosen frame program.
Group up to eight programs sharing 32 KiB, 64 KiB or 128 KiB uncompressed:
release-first order versus same path/frame across releases. Accept only if
the result beats stock after adding a hypothetical 8-byte/group plus
12-byte/program directory. Every accepted group restored exact programs.
Sample 192 deterministic 4 KiB target ranges per family with no reuse between
requests; count each touched group's compressed payload once per request.

All three caps matched (the eight-frame cutoff bound first).
Payload plus directory fell about 12% for curl and 9% for nginx and zstd.
Estimated 4 KiB cold payload traffic rose 6.6–7.9×. Ordering by matching
path/frame yielded a modest reduction in curl overfetch vs release-first,
not a general storage win. No product format proposal. Consider isolated,
explicitly cold data or much smaller groups only after costing sparse reads.
These are frame payload and hypothetical directory bytes, not ext4 or S3 results.
