# MA1849: Physical verifier scratch savings were small in one-output consolidation

DF79 native warm preset consolidation from identical closed clones.
Three paired runs each on stock and Go-source-derived 400-object fixtures.
Compared the existing verifier with [MA1844](../MA1844/)'s sized buffers;
the rest of the engine, including context coverage, was identical.

| Total allocation | Existing verifier | Sized verifier |
|---|---:|---:|
| Stock small-record fixture | 32.97 MB | 32.45 MB |
| Go-source fixture | 145.15 MB | 144.92 MB |

Stock CPU median 52.28→47.16 ms, source-derived 92.11→97.49 ms.
Timing is mixed. Each arm transported 600 records with identical retained
payloads and output sizes, and all 36 signed post-reopen reads matched.
The large helper savings are not a large consolidation win when one
output pack uses the affected verifier. No general repack default;
the remaining viable case is actual deep verification across many packs.

Reproduces with the adjacent Go test/launcher, MA1844 generator, exact
pinned package and LR596 corpus.
