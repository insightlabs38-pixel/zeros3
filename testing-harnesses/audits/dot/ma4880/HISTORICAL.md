# Exact compatibility fixture

The pinned owner tests TestAuthorityClosureSyncReplication and
TestAuthorityReplicationToNewAndOldDestinations execute the real pre-authority
generation dfbbc8b95a25814840a124df0b88be3d1ad44008. The initial focus run
passed the new signed and direct-writer tests but did not qualify: those
two original tests could not git show files from the temporary source matrix.

GitHub commit and tree confirmed 419d562761e93b1a80c3ab18071e883646904b7a:
go.mod 09e4dd65a72eddfb3bb72c77194adda5226883e4 and zeros3.go
3d508a5bd23206a3f4c67ef3e8859891c1b4bc9b. Reconstruct from the immutable
public raw source, verify both Git blob IDs, and fingerprint the compiled
old binary. Use the owner test's existing ZEROS3_BINCACHE mechanism. The
owner tests and fixture contents are unchanged; a different historical
binary invalidates all relevant runtime phase receipts.

In the initial deliberate retire-all check of the new signed fixture, the
small typed reference expected CDC-only authority. The retire-all hook
had produced an authoritative body. Calculate the reference flag and
closure components from the pinned fixture's real authority records and
present chunks rather than assuming defaults. This changes only the new
audit test, not owner tests or production code. Repeat both new owner
test binaries with the corrected test fingerprint.
