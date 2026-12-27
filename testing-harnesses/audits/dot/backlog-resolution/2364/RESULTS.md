# Result: existing signed literal Compose supports aligned scientific ingest
Exact DF231 native reference build/panel 0. Actual 8 AMReX files /139 fields, complete signed data/selected field proof and native post-repack. Ordinary vs internal direct vs existing signed Compose literal range:
- allocated 10,825,728 /9,789,440 /9,789,440 bytes.
- full selected fields 12,061,184 returned; measured native pack input 17,042,341 /10,940,852 /10,940,852 bytes (−35.8%).
- sparse 29 field selection 2,425,344 returned; input 3,793,290 /2,227,123 /2,227,123 bytes (−41.3%).
- signed literal 12,061,860 producer bytes →16,086,005 JSON wire bytes, upload elapsed2.04s in one local panel vs ordinary107ms/internal117ms. Exact literal method incurs base64 serialization and signing overhead, not new-format fixed ceiling removal.
No temporary source root. Existing signed Compose already exposes verified aligned ingest for bounded objects; avoid inventing competing API. For large streaming workloads investigate framed binary requests or a signed upload staging path independently, preserve range boundaries and whole proof. No default, new protocol or physical transfer claim.
