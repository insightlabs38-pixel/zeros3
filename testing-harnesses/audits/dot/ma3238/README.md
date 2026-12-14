# MA3238: Verify actual loose-part reclamation

Pre-staged exact content chunks as normal loose CAS, then used
actual UploadPart journaling for 16 older uploads. A younger
same-key session and an ordinary object each shared live bytes
with an older upload. Grouped J2 expiry ran under online GC;
the expired IDs were absent after owner reopen, all exclusive
old digests and paths were gone, and all shared data matched.

Both normal and race independently observed:
- Affected allocated extent bytes: 1,196,032 → 147,456, freeing 1 MiB.
- 27 exclusive chunks removed, 3 live shared chunks preserved.
- Maintenance reported 1,003,520 logical reclaimed file bytes.

This is exact on the deliberately loose ext4 fixture, not
device trim, the whole-store footprint, or more data reclamation
than serial expiry. MA3245 tests genuinely sealed mixed packs
and prices repack writes separately.
