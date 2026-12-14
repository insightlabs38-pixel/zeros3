# MA2956 · Avoid a redundant frame copy in bounded regroup

After the MA2955 two-pass read verifies the exact serialized
legacy payload, construct its identical header and CRC directly
in the owning group buffer. Borrow one pending payload until the
next read. This compares two bounded implementations rather than
repeating the retained-vector baseline. Keep verified raw identity,
group cuts, directory syncs and both abrupt-restart checks. No
default or writer hot-path change from this test.
