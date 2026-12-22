# DF132-I3: bounded hierarchical reference pages priced against actual reads

Independent exact codec and cold-read economics, not a production format or default. DF135 pin 6a8f18084021014b79f5b379c56c77554baa746e. Uses the authentic paid reference collections from unit065 and separate predeclared CLDR numbers / Gateway API CRD families fetched after the initial design, with exact member manifests.

Two actual data-only prototypes exercise **one-level** reference page dependencies: the parent page remains independently decodable and all dependent bytes are reconstructed and digest-checked. The first uses a group's first 32 KiB page as the anchor (stride 4/8/16), compares native DEFLATE preset and native relative-program encoding against current page payloads, charges two bytes for discriminator and ordinal, and retains incumbent unless shorter. The actual native reference chooser/record coder determines page inputs and chosen relative-record read traces. The native relative decoder obtains the exact set of pages touched by each chosen record; estimate extra cold anchor payload bytes and extra reads, without assuming free remote GETs or warm-cache hits. No native metadata, write or relocation behavior is mutated.

| Authentic family | Best fixed page reduction | Total pack payload gain | Actual relative cold page payload ratio |
|---|---:|---:|---:|
| cert-manager | 10.76% | 7.45% | 0.936 |
| CLDR dates | 9.99% | 2.78% | 1.045 |
| FormatJS | 2.00% | 0.23% | 1.130 |
| Prometheus | 10.99% | 5.84% | 0.982 |

These are best observed fixed stride/codec variants, not prospective winner estimates. Most wins use a preset anchor rather than a relative program. The byte gain in CRDs is real, but fixed placement legitimately adds reads.

## Prospective co-use selection

A second prototype trains only on even-indexed actual chosen relative-record read traces; odd-indexed traces are held out. Choose earlier independently coded anchors among the four most co-used eligible pages; compare exact DEFLATE preset bytes. Two predeclared policies: strict no-extra-read on training, or cost-aware with observed compressed byte savings, charged anchor reads and conservative 4 KiB equivalent per additional read. Each anchor remains independent; no chain. Candidate pages are exact verified bytes. Size decisions see all the source pages (as a real encoder would); held-out read traces never determine anchor selection.

Cost-aware winner, with total selected pack payload and held-out cold accounting:

| Family | Actual selected total payload old→new | Held-out page payload old→new | Extra requests / actual requests |
|---|---:|---:|---:|
| cert-manager | 156,073→136,161 | 1,872,810→1,652,616 | 12/25 |
| CLDR dates | 1,066,160→1,065,444 | 38,826,158→38,595,197 | 23/439 |
| FormatJS | 8,978,385→8,957,200 | 175,311,658→170,240,929 | 206/661 |
| Prometheus | 369,366→352,345 | 8,531,798→7,932,090 | 24/71 |
| Fresh CLDR numbers | 2,738,280→2,721,516 | 112,712,892→109,530,447 | 142/1,224 |
| Fresh Gateway CRDs | 279,601→265,552 | 8,010,350→7,262,028 | 9/84 |

Strict no-extra training does not generalize to all unseen requests: cert-manager holds zero extra in this panel, but FormatJS, Prometheus, CLDR numbers and Gateway show new extra reads in holdout. Therefore not a safe guarantee. Cost-aware training produces material 5–13% pack **payload** reductions on the three real CRD families, and lower held-out cold page bytes on all six. Locale pack payload advantage is small despite lower byte totals; extra round trips can dominate remote service. The measured cold payload ratio does not establish physical I/O timing or object availability.

**Disposition:** prioritize an independently fenced native preset-anchor prototype; avoid default promotion until actual native pack/verify/read, local-vs-shaped-remote, repair and lifecycle qualification. Anchor dependency must be bounded to one earlier independent page, closed by the existing pack lifetime, and all parent/dependent page digest proofs retained. The experimental exact decision/codec source, raw receipts, and actual source manifests are preserved; no cumulative artifact touched.
