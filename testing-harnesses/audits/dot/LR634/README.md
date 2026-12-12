# LR634: small histories can retain a whole mixed pack

Four releases per family are stored in sub-1 MiB pieces under
versioned part keys. Moving the resulting pack cold does not
split live manifests from body chunks. Stock dry-run offload
reported zero eligible packs and exact acknowledged objects
read back from the unchanged local store.

| Family | One cold pack file | Live logical body bytes | Live logical manifest bytes |
| --- | ---: | ---: | ---: |
| curl | 16,812,773 B | 16,773,615 B | 11,232 B |
| nginx | 4,949,805 B | 4,937,323 B | 3,528 B |
| zstd | 9,465,938 B | 9,442,628 B | 6,615 B |

Each row has body and metadata in the same file and no live loose
chunks. File length is not allocated ext4 blocks, and body length
is not a promised offload saving. Both the binary live-set path
and the materialized compatibility map returned the identical
physical pack accounting. Measuring the latter without first
materializing its chunk map is not a valid body occupancy test.

Reproduce with this test on DF79 and LR631_CORPUS containing the
twelve tarballs pinned by LR631. Run TestLR634SmallHistoryOffloadGeometry
once. This is diagnosis, not a new offload policy; next test the
existing tier rebalance workflow as the non-code intervention.
