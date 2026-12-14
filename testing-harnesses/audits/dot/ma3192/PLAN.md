# MA3192 · Qualify guarded repeat-open reproof

MA3188 and MA3189 both cut index heap roughly 75% across multiple
signed opens. Test a standalone default candidate only for paged
snapshots with at least 1,024 entries and no more than 4,096 proof
pages per live index. Keep token charges and count unchanged.
Legacy and small paged opens still use the original decoder. Share
only read-only arrays within one table and only after rereading and
hashing every proven page and the original descriptor; do not cache
an open verdict. Missing pages and changed frames fall through.
Validate four independent tokens, concurrent same-ID opens, exact
ordinary and portable replies, loss/delete, unrelated-ID isolation,
guard behavior, the exact inverse, and both Linux builds.
