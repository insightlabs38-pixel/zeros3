# DF63 snapshot review order
Use the exact closed DF63 pin `ed7845dbe22cbea82ff60203d6208f77333a4e24`. The first three are independent review patches, not production merges. MA759 is an add-on to exact MA754.

**Base combined review artifact:** [MA764](MA764/RESULT.md) composes the five listed/qualified snapshot edits on pristine DF63 and excludes all decode memos. Use it instead of manually stacking those individual patches. Separately qualified MA745/749 are not part of this artifact.

- [MA750: Graph root IDs](MA750/RESULT.md). Canonical parse already proves exact lowercase text, so capture omits redundant reformatting; returning a canonical root ID uses stack scratch for formatting. Five focused race tests. The 17.4% capture memory reduction is a component result.
- [MA752: Graph snapshot fingerprints](MA752/RESULT.md). A 256-byte stack buffer feeds exactly the same bytes to SHA-256. Six focused race tests. Full native delta mark allocated bytes fell 10.1% with one snapshot and 12.7% with twelve in the repeated holdout; none without snapshots.
- [MA754: Paged descriptor scan](MA754/RESULT.md). Verify the same portable SHA without assembling the discarded frame. No skipped page reads/checks. Portable read/export still produces exactly the original output. Seven focused race tests including the true pinned golden fixture. Native paged scan allocated bytes fell 17.1%; legacy control unchanged.

- [MA759: Bounded paged entry capacity](MA759/RESULT.md). Apply on exact MA754; cap initial entry capacity at 2,048 while preserving empty shape and full verification. Six focused amd64 race tests, with the pinned golden. Native recheck saved 15.8% / 11.2% allocated bytes beyond MA754 at 960 / 6,144 rows.

- [MA760: Tree-local raw snapshot scratch](MA760/RESULT.md). Independent add-on to MA754; still reads and verifies every page, retaining no decoded memo across trees. Six focused race tests, 14.6% fewer allocated bytes in repeated native paged scans.

**Qualified extension:** [MA778](MA778/RESULT.md) applies after MA764 and combines MA766/771/775. Twelve focused race tests and both Linux standalone builds passed. MA767’s publication tradeoff and MA777’s legacy read experiment remain separate.

Do not sum memory effects or apply several generated producer-hash changes in series. Combine only the intended source hunks, regenerate the source fingerprint once, and recheck per-kind sums and combined behavior before using a combined variant. No full test suite, production or peak-memory claim.
