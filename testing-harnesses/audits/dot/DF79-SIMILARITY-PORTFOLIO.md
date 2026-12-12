# DF79 similarity index portfolio

Exact read-only base: `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`;
engine Git blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`.
This handoff is evidence for integration on the development branch,
not an update to that branch. Keep these independent from the
storage carry and Verify bundles.

| Qualified candidate | Measured effect | Scope |
|---|---|---|
| [MA1907 exact multichain sketch](MA1907/) | Full index stage CPU 23.39→15.14 ms small, 72.33→39.58 ms wide | Same catalog, similarity ranks, posting digests, SHA and boundaries |
| [MA1926 exact zero-block shortcut](MA1926/) | Full stage CPU 92.60→17.84 ms on genuinely zero-heavy objects; ordinary controls unchanged | Standalone four-chain + zero-span patch; same SHA proof still reads every byte |
| [MA1905 streamed tombstone reads](MA1905/) | 15.28→2.11 MB allocated at 524,288 IDs | Historical MA55 port; exact ordered IDs, all checks kept |
| [MA1906 bounded durable tombstone writes](MA1906/) | 2.10 MB→18.65 kB allocated for large file, median wall unchanged | Same temp/write/sync/rename ordering and bytes |
| [MA1911 combined tombstone read/write](MA1911/) | Combined qualification, no additive performance claim | Supersedes MA1905 and MA1906 for integration together |
| [MA1917 catalog reuse](MA1917/) | Reuse-phase CPU 30–37% less in tested nonempty workloads | Same live, retired and reactivated IDs, exact row bytes and retained hardlinks |

[MA1932](MA1932/) combines tombstone I/O, catalog reuse and verification,
and posting-run scratch as one qualified metadata patch. Use it
instead of stacking those independent patches. The sketch is separate.

[MA1939](MA1939/) independently qualifies private query scratch across
posting runs. This changes the query buffers, not the directory layout
or MA1932 generation logic. Do not stack producer stamps blindly.

MA1899 is a dual-presized reference, not a patch to stack with MA1905
or MA1911. Other experiments: [MA1910](MA1910/) screened a cursor initially; [MA1914](MA1914/) then validated the exact batch/cursor combination. There is
no bitmap default, and [LR615](LR615/) bounds a hypothetical format
change. [LR614](LR614/) separates exact arithmetic and layout proofs
from measured CPU on the actual engine.

## Reproduction

Fetch the pinned source revision and the audit publication ref into
your checkout, without switching your work branch. Invoke:

```bash
bash testing-harnesses/audits/dot/reproduce-df79-similarity.sh \
  /path/to/local/zeros3 AUDIT_REF /new/private/workdir sketch
```

Use `query` for MA1939 posting queries. Use `metadata` for the MA1932 bundle. Use `sketch-zero` for the standalone MA1926 sketch, or `tombstone-read`, `tombstone-write`, or `tombstone-io` for the other
modes. A mode extracts exact DF79 source to fresh scratch. Pass
`--prepare-only` to reconstruct without running tests. Each patch
owns a producer source stamp; combine logic and regenerate once
when integrating multiple independent patches.

[Fresh preparation receipt](MA1911/PORTABLE-SMOKE.md): exact local engine blobs for both similarity modes.
