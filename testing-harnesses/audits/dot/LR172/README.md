# LR172: custom field dispatch still pays the XML token cost

**NEGATIVE_WITH_EVIDENCE for a runtime parser change.** Modern structured parsers separate structural scanning, projection and validation. Test the lowest-risk analogue in ZeroS3's standard-library stack: dispatch a known remote inventory record's fields directly while keeping encoding/xml tokenization and typed scalar decoding. Do not discard unknown bytes, relax parsing, or claim partial validation.

| LIST records | Heap old → projected token dispatch | Candidate / stock A/A |
|---|---:|---:|
| 32 | 69 → 59 KB | .989× / 1.020× |
| 1,000 | 2.09 → 1.77 MB | 1.006× / .945× |
| 4,000 stress | 8.65 → 7.37 MB | 1.049× / 1.155× |

Eight fixed shapes plus 3,500 generated pages exercised repeated attributes, namespaces, entities, nested unknown elements, numeric fields, truncation, and acceptance/error selection. On accepted inputs the fields matched. Custom dispatch reduces allocation but does not reliably improve parser wall time. It introduces an additional parser implementation and testing obligation despite leaving all tokenized XML work intact. No runtime change. The better native gains are MA295's bounded streaming body and MA296's scratch accumulation after page acceptance.

These inputs are local and synthetic. The 4,000-record case is a stress case, not an AWS page-size claim. [Sources](SOURCES.md) · [Reproduction](REPRODUCE.md).
