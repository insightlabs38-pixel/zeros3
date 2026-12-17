# MA4730 complete: partial expiry through real offload and collection

DF121/122 exact owner. Staged expiry leaves 24, 16, 8, 1
and 0 of 32 roots. Actual history prune, local GC, remote collection,
signed remote listing and exact local live-object readback. Compare separated packs,
bounded 32 KiB grouping and one 512 KiB target, with expiration
cohorts either adjacent or interleaved. All six cells passed normally
and under race on ext4, with identical allocation and retention rows.

At eight survivors, aligned 32 KiB grouping leaves 74,704 remote
bytes and 24,576 local allocated bytes; interleaved leaves 186,760
remote bytes and 61,440 local allocated bytes. With no grouping,
both layouts leave 50,336 remote and 98,304 local bytes. With the
large target, both retain one 198,864-byte remote group and only
12,288 local allocated bytes, even at one survivor. The remote body
is freed when the last live root is gone. These are object bytes and
ext4 allocated blocks, not provider device writes or WAN timing.

Preserve direct units when one long-lived member would hold a large
immutable group. Adjacent expiry groups can make a bounded target
much cheaper during intermediate expiry, but this fixture knows the
ordering; no automatic release prediction was tested.
