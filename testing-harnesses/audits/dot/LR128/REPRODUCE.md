# Reproduce LR128
Frozen base is MA191, SHA-256
`a6294a9f85ec17756de1736c75bf58bd82f6d3bb632feeaa3b44458a9b614c7b`.
Layer MA192 and MA193 to obtain candidate SHA-256
`fb8be2309f4e88cbabd8af727b0c756aa8486c9d190a60d841218158c42d9fa8`.
Use separate Go 1.27 scratch directories, LR125's go.mod,
LR127's store_test_shim.go.txt and LR128/code/lr128_test.go.txt
from the active checkpoint, renamed as Go files. Compile each binary.
Use explicit mounts: verify TMPDIR with df -T before timing.

```bash
export TMPDIR=/path/to/ext4/private-scratch
mkdir -p "$TMPDIR"
df -T "$TMPDIR"
export GOMAXPROCS=4 LR128_N=768 LR128_BYTES=65536 LR128_WRITERS=4
export LR128_READERS=2 LR128_REPEAT=3 LR128_TARGET_MIB=8 LR128_SHAPE=distinct
for label in b0 c0 c1 b1; do
    exe=base; [[ "$label" == c* ]] && exe=candidate
    LR128_VARIANT="$label" taskset -c 0,1,2,3 ./"$exe".test \
        -test.v -test.run '^TestLR128LiveSeal$'
done
```

Use targets 32 and 256 MiB (one-roll/no-roll) and target 8 MiB with
LR128_SHAPE=shared. Dense ext4 uses 4,096 1 KiB records, target 2 MiB,
with and without readers. Repeat P2 on an equivalent CPU mask.
In the independent reverse-order panel the labels are c1/b1/b0/c0/b0/c0/c1/b1,
with two samples per label. The first set of main logs is tmpfs, not ext4.

For the ext4 phase-only control use the same explicit TMPDIR with
MA191's TestMA191SealPanel at 4,096 or 32,768 rows, in MA191/192/193/193/192/191 order.
Each run verifies the complete resulting pack and prints its ID.
Concatenate raw/receipts.tar.gz.* before extracting with tar.
