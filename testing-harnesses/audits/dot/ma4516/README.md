# MA4516: public-corpus pack holdout moves append optimum to 2 KiB
On real 617-feature ISOLET Vortex writer outputs, use the independently verified native v1 locator, actual pack builder with production compression, ext4 allocated blocks, reopened ordinary CAS and exact native concat reconstruction. This is an isolated pack experiment, not normal CDC or a deployed ingest path.

| Retained allocated bytes | Whole registered segment | 1 KiB | 2 KiB | 4 KiB |
|---|---:|---:|---:|---:|
| One edited field | 5,324,800 | 5,820,416 | 5,488,640 | 5,324,800 |
| Scattered updates | 10,436,608 | 7,696,384 | 8,437,760 | 10,350,592 |
| 256-row append | 10,743,808 | 9,031,680 | 8,892,416 | 9,318,400 |

2 KiB retains 17.2% less than whole segments in the real append fixture, versus 4 KiB and 43.6% in the small synthetic witness. The public current-only append is 5,574,656 whole, 6,225,920 at 1 KiB, 5,877,760 at 2 KiB, and 5,660,672 at 4 KiB. This changes the tradeoff after history expires.

The first ordinary 1-KiB append attempted to store a 271,189-byte recipe as a direct pack record and was correctly refused by the existing 256-KiB cap. Use production CDC chunks plus the exact existing virtual descriptor wire, include allocated descriptor bytes, and reverify after open. Preserve the earlier three successful ordinary arms without rerunning them, rerun only the failed 1-KiB ordinary arm, and independently validate all arms under race. The raw-noindex comparator does not include descriptor/index/physical effects; the actual allocation column does.
