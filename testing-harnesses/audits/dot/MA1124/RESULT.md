# MA1124: clean narrow physical-page column-state allocation

Follow-up to MA1122’s measured allocation improvement. The clean variant uses a column base index and the existing state array; it does not add a state lookup branch on each access. Only choose one-column state when a non-empty range lies entirely inside a single validated data or dictionary segment and the schema has at least 64 columns. Multi-page ranges, small schemas, exact source bytes, persistent layout and codec behavior stay unchanged.

[Apply after MA1106](parquet-single-column-after-ma1106.patch), not the MA1125 optional stack. Zero-fuzz reapplication gave the exact candidate SHA. All three regenerated source files matched their original MA1122 hashes. Focused and race each checked 224 signed ranges over the 512-column dictionary Snappy V1, 768-column plain V2 and 12-column control, plus three whole files, one-column geometry for each, deep Verify and strict producer identity. Includes cross-page controls.

MA1122 measured about 10–14% lower allocation on the two wide fixtures and no material narrow allocation change; its narrow CPU control moved and those CPU ratios should not guide adoption. This clean variant's native result establishes scope and correctness, not additional timing. Test natural wide producer data before broad integration. No changes outside the audit branch.
