# F47 coded captured backup: metadata-heavy physical frontier

Follow-through to [unit 107](../107-coded-captured-backup/README.md) on DF135 owner `6a8f18084021014b79f5b379c56c77554baa746e`, using the exact independent [unit 057 protection port](../057-pack-protection/changes.patch) as the only dependency. Unit107 established exact recovery from all 15 two-domain omission combinations with pack-dominant archive data. Here intentionally increase real namespace/inventory/journal metadata versus data-pack bytes, and actually materialize and verify three complete independent copies to compare **both logical and filesystem allocated bytes** with the coded generation.

The source is one authentic ZeroS3 historical gzip plus 600, 2,500, or 15,000 durable small-object names over 128 recurring value bodies. Capture the actual stopped native store and original inventory. Encode actual native sealed pack files with 4+2 columns and copy all nonpack metadata and inventory into three replicas. For the full-copy comparison actually construct three new complete images on the same allowed scratch filesystem, with the same ordinary copying semantics, and verify each against the original inventory.

| Small durable keys | Nonpack share | Three full copies, logical | Coded logical | Three full copies, allocated | Coded allocated | Allocated saving |
|---|---:|---:|---:|---:|---:|---:|
| 600 | 4.15% | 5,385,006 | 2,815,066 | 5,455,872 | 2,924,544 | 46.40% |
| 2,500 | 13.28% | 6,623,721 | 3,763,359 | 6,709,248 | 3,883,008 | 42.12% |
| 15,000 | 34.76% | 14,936,070 | 10,081,544 | 15,015,936 | 10,211,328 | 32.00% |

The largest actual captured image is ~4.98MB with 1.73MB nonpack bytes. Logical savings decrease predictably as replicated metadata dominates: 47.72%, 43.18%, 32.50%. This is measured actual pack/metadata file and directory allocation on one filesystem, not an extrapolated storage ratio, provider bill or remote network result. The coded generation includes per-domain catalogs and identity overhead.

In each independent panel, repeat five representative omission pairs: (0,1), (0,3), (1,2), (2,4), (4,5), covering both losses among metadata replicas, mixed metadata/other domains, and two non-metadata domains. Every restore reconstructs all native packs from surviving verified columns, restores exact original inventory, opens and deep-verifies the native store, and byte-compares the original gzip body. All 15 checks pass, with the original exact inventory identity recorded for each panel. The prior all-pairs coverage was separate unit107 and is not repeated in each metadata lane.

## Disposition

Held architecture, now stronger economic evidence across metadata fractions through 34.8%: meaningful benefit persists in all tested panels, but decreases as expected. A native managed-backup implementation still requires generation binding to the actual registry and durable interrupted-publication/recovery protocol, coordinated retirement/collection, bounded streaming reconstruction, and real independently managed domains. Keep this distinct from ordinary F47 pack protection and existing full-copy backup workflows. No new default, public protocol or cumulative work. Actual code and receipts retained.

Reproduce with Go 1.27, owner plus unit057, both test files here; ZEROS3_CODED107_ROOT points to earlier unit093 historical corpus, ZEROS3_CODED109_LEAN=1 and ZEROS3_CODED109_SMALLS=600,2500,15000 in separate TestBacklogCoded109 runs.
