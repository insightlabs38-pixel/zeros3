# DF132-I2: exact cross-pack reference reuse on genuine release families

**Held representation/lifecycle research.** Independent current owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e`. Current native reference packs construct the reference afresh; reference pages are aligned at 32KiB boundaries and stored in the local pack. This study distinguishes (a) exact whole-page dedup across packs, (b) repeated content-defined sub-page segments despite differing layout, and (c) reuse of a previously paid reference against actual new records.

For each public CLDR dates (2 releases), FormatJS locale (2), cert-manager CRD (6), and Gateway CRD (5) release directory, split each actual file with native CDC. Test isolated release packs with intra-pack dedup, then a same-family global exact-content dedup lane that removes file chunks already present in prior generations. For each batch run current native `choosePackReference`, encode with the actual native relative codec plus ordinary static/DEFLATE/raw fallback, and physically publish the pack. Every reference page decodes with the native domain-specific page digest and exact content; every logical body is read through native CAS and checked against original input. Compare previous admitted reference against the same new records: publish a native **proof pack with a local copy of its pages**, preserving current format and proof semantics. Price a counterfactual external reference only by subtracting the physically duplicated page records and charging 40 bytes per referenced page plus a 32-byte parent reference. This does not implement or qualify cross-pack references; it assumes an already-retained, exact previous reference and excludes metadata beyond that explicit lower-bound pointer envelope, repair and changed retention cost.

## Initial panel

All 30 release-generation panels (full and exact-dedup lanes) and their native proof packs validate. Across all tested reference pages, exact shared aligned pages are zero. Nevertheless, exact SHA-256 content-defined reference segments recur extensively; adjacent reference layout changes partially destroy aligned identity. In the global-dedup lane, aggregate repeated sub-page content is 164,314 B (CLDR), 917,815 B (FormatJS), 601,338 B (cert-manager) and 1,315,831 B (Gateway), counting segment occurrences relative to preceding paid references.

| Global-dedup family | Later packs with an eligible previous reference | Actual independent native packs | Counterfactual previous-reference external price | Change |
|---|---:|---:|---:|---:|
| CLDR dates | 1 | 486,424 | 510,639 | +5.0% |
| FormatJS locale | 1 | 3,561,510 | 3,573,411 | +0.3% |
| cert-manager CRD | 5 | 240,213 | 154,101 | −35.8% |
| Gateway CRD | 4 | 451,537 | 225,451 | −50.1% |

The large locale families have substantial exact repeated segments but little or negative net benefit when reusing an entire prior reference after normal cross-release dedup. In the full isolated lane, CLDR/FormatJS improve only 0.5/1.3% versus later native independent packs, while cert-manager/Gateway remain strongly favorable. The small, highly repetitive schema families pay tens of KB for a new reference in each tiny pack; a shared reference is much more relevant there.

Those sums are pairwise counterfactuals: every prior independently chosen reference is available. If a later generation itself points to an earlier reference, that particular independent reference may not exist. A chain must not assume both an independent and a reused representation for free. The follow-up therefore tests one fixed, genuinely paid first-generation anchor across all later releases of the two longer families. All proof packs still retain local exact pages in the test. A production design would make only the validated shared reference content an explicit live dependency, protect GC, repair, migration and old-reader features, and price root retention rather than pinning arbitrary complete old packs.

## Fixed paid anchor (second native pass)

For the two longer release histories, preserve the **first** actual reference as the only stable anchor and use it for each later generation irrespective of its own native reference. New packs are physically staged with all local pages and exact native readback, independently confirming candidate correctness. Counterfactual external storage charges the same explicit per-page/parent references.

| Global-dedup family | Independent later packs | Previous-reference pairwise lower bound | Fixed first anchor external | Fixed anchor physical proof packs |
|---|---:|---:|---:|---:|
| cert-manager (5 later) | 240,213 | 154,101 | 204,783 | 315,138 |
| Gateway (4 later) | 451,537 | 225,451 | 377,535 | 619,419 |

Fixed first anchor offers a more conservative 14.7%/16.4% incremental saving versus independent later packs, contingent on native external-page support and retaining the already-paid first reference closure. The pairwise 35–50% numbers overstate what a single fixed anchor can sustain as templates drift. Gateway's last generation (from the first anchor) already reverses compared with independent native packing. Physically duplicated proof packs are **larger** than independent packing, so no currently supported representation realizes the counterfactual reduction. This supports a future selective stable dictionary/reference epoch for repetitive schemas with an explicit drift/retention price, not unconditional cross-pack dependencies or a default for locale aggregates. All initial and fixed-anchor physical packs verified exact native bytes.

Reproduce on Go 1.27.0 with exact owner source and the test file from code. Set ZEROS3_REF99_ROOT to the parent holding the original ref64-structured and ref72-structured release corpora (original public acquisition manifest files in raw). Run TestBacklogRef99; the two extended fixed anchor panels can be selected with TestBacklogRef99/(certmgr-crd|gateway-crd). Full raw receipts retained. No native production change or cumulative work.
