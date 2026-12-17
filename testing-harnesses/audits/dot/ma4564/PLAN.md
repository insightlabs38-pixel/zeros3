# MA4564: reuse bounded sparse-file scratch throughout backup and restore
DF119 uses a new 1 MiB buffer for each sparse-copy/hash call, including
each side of a successful hard-link check. Retain two independent
hashes, sparse hole semantics, atomic rename, and file/directory flush
ordering. Compare actual Go distribution files, empty and hole-heavy
controls on ext4; verify all inventories, bytes, allocation of sparse
data and link relationships. Clean patch must also pass DF119 crash
and proof tests on the new read-only owner with both Linux builds.
