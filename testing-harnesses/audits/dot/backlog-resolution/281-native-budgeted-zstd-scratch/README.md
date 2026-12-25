# Native budgeted exclusive Zstd restart workspace

**Accepted independent patch** on DF147 exact source de6605d6d733d87d1abbf3f839be305e9b36b86d, successor to 279. A single idle restart workspace uses existing parsed-representation cache spare budget, charged as actual backing array capacities plus 128 bytes. Admission limited to a third of the existing cache maximum, never evicts immutable entries for admission, and scratch is discarded first under pressure. Exact same window and ring shape only; full head and prior-link reset outside lock. Checkout removes idle charge because it is active worker scratch; return is exclusive and purge epoch prevents outstanding loans from repopulating a purged cache. Cacheless proof and nonrepresentable shapes allocate normally; no data or wire-format changes.

Two authentic native canonical Zstd sources, full source SHA proof and repeated exact 4 KiB compressed ranges (12 per arm), actual small 8MiB no-admission control vs normal 96MiB cache. Default source allocation 373.42→247.59 MB (-33.7%); smaller-block source349.90→266.02 MB (-24.0%); idle charge25,165,952B. Normal wall medians 361→307 ms and375→420ms respectively, with substantial host noise. The evidence supports reduced allocation traffic with no additional uncharged residency; not a universal latency/RSS win. A lone read may retain scratch within the existing budget; pressure drops it before immutable parsed entries. Actual cache checkout/release, purge epoch, fully charged pressure and independent concurrent exact native readers pass. The smaller actual source race panel passes78.99s, including native concurrent ranges and pressure; median 6.30→5.83s under race (do not project absolute race timing). Producer identity and exact native replay pass.

Reproduce with pinned DF147 and Go1.27, TestBacklogZstd281Scratch, TestDF45ProducerIdentity, authentic compressed fixtures in fixtures.sha256. Replayed engine e4850894985dee7f9dedc89777259af0a071d3c9. No combined or cumulative patch.


## Complete independent evidence

The numbered evidence-*.b64 files in this directory are consecutive parts of one base64 stream. Concatenate them in lexical order, decode using a standard base64 decoder, verify SHA-256 bfcfb78811a0ad6e9a0b1a36ec0250fe18a29536c47b2ed4774e2b0075a79853, and unzip. The ZIP holds the exact original per-study files (source/tests, patches, raw receipts and fixture instructions). Use the recorded owner pin. This is not consolidated code.

The standalone native.patch is the same exact original patch as native.patch in the evidence archive.
