# MA1136: standalone sparse virtual offsets with measured cache rewarm

**Qualified optional patch, with an upgrade tradeoff.** [Zero-fuzz standalone source diff](sparse-virtual-offsets-df6768.patch) on bare closed DF67/68. For validated descriptors with at least 128 refs the store-backed component reader keeps one int64 offset per 32 refs. Smaller descriptors retain dense offsets. Exact search bounds, physical chunk digest checks, partial EOF, read-ahead comparison, data format and stock charge rules are preserved. Do not stack unmodified with MA1130/MA1132, whose charge requires dense offsets: MA1137 evaluates explicit compatibility.

Normal and race verified **144 signed packed mixed-length reads each**, deep Verify, no fallback, and the arithmetic above 4 GiB. Cached offset tables at 48/128/640 refs measured 392/32/160 B. This is retained offset-array capacity, not RSS, disk storage, or a standalone CPU claim. Strict identity passed and the reconstructed source matches its SHA.

Shared virtual reader changes reached producer fingerprint kinds **C, O, P**; both generated blocks are separately checked. This re-keys disposable optimizer metadata, not object representations. The native scratch transition seeded prior fingerprints, switched to the validated new ones, and compared canonical plans to cache-off. It missed 18 options and preserved 8 shortlist hits, then hit all 18 options on the next pass, with identical canonical graph in both normal and race. This is a fixture-scale rewarm check, not the cost for a large existing cache.

MA1138 is a separate Concat-only trial to see if preserving those fingerprints is worth an extra cold object open and serving path duplication. No defaults changed and no writes outside audit/dot.
