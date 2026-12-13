# MA2748: sealed authority record-group append buffers

This independent patch against owner engine
`fdb3c553890488ad1c9da2f38c94a96513e60944` ports the
capacity hints plus owned-buffer reuse selected in MA2744.
It does not alter parsing, frame/partition order, group thresholds,
durability, singleton ownership or rewrite logic. The writer
returns before reuse, and index application copies entries.

Both native fixtures reproduced the exact MA2744 group file hashes.
Eight focused and eight race tests passed, covering real B9 grouped
object lifecycle, mixed formats, fault checks, online compaction and
concurrent readers, plus producer identity. Linux amd64/arm64 builds
passed. Generated-only source stamp updates left producer closures
unchanged, and zero-fuzz apply matches the sealed blob. This is not
a new on-disk format or a substitute for a full process-kill matrix.
