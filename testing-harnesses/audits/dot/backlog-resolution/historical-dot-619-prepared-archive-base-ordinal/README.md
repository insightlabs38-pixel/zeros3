# Unit 619 — Exact archive verification base-ordinal memo
Individual DF159 owner patch, independent of all other units. For healthy native differential archives, a given base ordinal resolves to an immutable archive reader for the duration of verifyArchives. Memoize at most one pointer per external base ordinal (bounded 2 KiB), lazily, preserving the original first-match search on first use. Do not skip any record lookup, length check, archive member digest, independent canonical plan, or catalog check. Compare actual multi-base incremental archives and direct controlled base resolution with exact same archive identities. No publication or consolidation.


Exact original historical artifact sha256: 507719503c882c85ef1ff808121b2f6beb768c300a66b9ae9c0f0e3f5f5c8ec2. Independent study or checkpoint; not a cumulative patch.
