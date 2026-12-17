# MA4598: reuse the verifier's copy buffer without changing its proof
The already-qualified scratch patch covers copy, source/link checks
and resumed output. Independent checkBackupImage still gives io.Copy
a new limited reader and scratch allocation per file. Reuse one
32 KiB copy buffer and one reset SHA-256 context for the verified
inventory walk, retain the exact input limit and digest behavior,
and compare actual source-file and sparse fixtures. No changes to
the whole remote read, format or restore publication.
