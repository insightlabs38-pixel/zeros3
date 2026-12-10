# MA1104: independent repeat-admission add-on (staged)

Port the measured MA1102 observation rule as a small store-local bounded history on top of the clean MA1103 candidate. Use the same shared cache and eligibility budget; no overrides. Do not admit one-pass metadata, and distinguish generic shared-cache eviction from admission of cold typed plans. Verify signed same bytes after scan/return, history cleanup and Verify separation, under race and strict producer checks.
