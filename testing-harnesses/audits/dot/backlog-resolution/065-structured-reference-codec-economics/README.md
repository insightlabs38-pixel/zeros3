# DF135-I1: actual structured-reference coding and read costs

**Held as a general format/default; distinct measured structured follow-up to unit064.** Owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e`, pristine engine `09f279f0e8ef237400e423185b922abaf96ff9e2`. No engine patch. Preserve these results for the format and table-sharing decisions, not a cumulative replay.

The published DF132 collection plan was used for authentic locale and CRD sources: two CLDR date releases (1,158 files, 24.8 MB), two FormatJS locale releases (508 files, 128.2 MB), five Prometheus Operator CRD releases (50 files, 22.8 MB), and six cert-manager CRD releases (36 files, 5.83 MB). Fetch code, actual release/member SHA-256 manifests and full receipts are retained. The packages are data only. Records use incumbent native CDC and exact chunk deduplication. The actual native hot/warm reference chooser and actual selected record coder determine the inputs; none of the four collections refused reference. cert-manager completed after the first run had enumerated its directories and was measured separately, not omitted.

Each incumbent reference page is decoded and digest-verified; each actual chosen relative program is inflated to its exact bytes. Static codec candidate decode must match. Charge at least one encoding discriminator byte per changed payload, keep incumbent on losses. Unlike unit064, count all selected pack record payloads plus reference pages as the comparison denominator, including unmodified independent records; no physical block or index compression claim. Four alternating paired read trials cover exactly the winning pages/programs; the page’s digest and complete program bytes are still checked. This is codec-component read time, not whole-object GET or disk read time.

| Cohort | Page payload bytes stock → selected | Relative payload bytes stock → selected | Total pack payload bytes stock → selected | Median paired decode stock → candidate |
|---|---:|---:|---:|---:|
| CLDR dates | 296,451 → 275,340 | 663,972 → 656,822 | 1,066,160 → 1,037,899 | 15.49 → 28.54 ms |
| FormatJS locale | 1,030,269 → 945,413 | 4,242,899 → 4,155,034 | 8,978,385 → 8,805,664 | 34.92 → 67.44 ms |
| Prometheus CRDs | 196,353 → 191,012 | 173,013 → 171,757 | 369,366 → 362,769 | 9.77 → 8.42 ms |
| cert-manager CRDs | 108,068 → 106,453 | 48,005 → 47,758 | 156,073 → 154,211 | 4.41 → 2.47 ms |

Actual locale reference page gains 7.1–8.2% substantiate the original hypothesis on the right structured collections. Actual full payload savings are only 1.2–2.7%; selected component decode is ~1.8–1.9x slower on the two larger locale collections, but faster on the two CRD collections. The static encode adds about 462 ms (CLDR), 1,962 ms (FormatJS), 195 ms (Prometheus), and 120 ms (cert-manager) on this actual construction, independent of incumbent encode. No arbitrary hard cap, format rollout, or default claim. A future coder policy can leverage the measured family differences only with prospective held-out evidence and actual native physical/read lifecycle gates.

Next: investigate DF135-I2 shared tables to reduce repeated Huffman table metadata/decode setup, rather than attempting to justify a new format solely by page compression. Other structured references are good candidates for DF132 hierarchical grammar. The script is independently replayable on the owner with `ZEROS3_REF65_STRUCTURED` pointing to the acquired complete collections, and the test can restrict the case with Go's `-run`. Existing 064 data/control work is untouched.
