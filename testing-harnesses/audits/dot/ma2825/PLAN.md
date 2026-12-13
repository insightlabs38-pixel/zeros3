# MA2825: bounded raw-only verifier after the wide holdout

MA2822 saved time and allocation on small raw payloads, but the maximum
late record slowed V1. Test a same-binary guard for fully buffered raw
files no larger than 256 KiB, with zero coded/dictionary entries, versus
both stock and unrestricted borrowing. Include real raw 4 KiB pages,
64-byte records, actual compressed records and late wide control. This
only applies when there is no logical-data callback and no salvage
callback. All original exact content and file hashes remain required.
Do not promote without a clean independent artifact and actual caller
coverage. No change to the normal signed read or raw direct-write path.
