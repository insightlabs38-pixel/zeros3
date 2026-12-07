# LR277: genuine CLR item hashing reads nearly all bytes in logical order

**Native exact whole proof on both official Microsoft assemblies.** No unrelated app code executed; image bytes were treated strictly as fixtures. The official System.Text.Json (580,360 B) and DependencyInjection (92,952 B) were both natively parsed, reconstructed and checked against original whole SHA. Root manifest wire identities are in the receipt.

| Phase | System.Text.Json | DependencyInjection |
|---|---:|---:|
| Item hash starts immediately after previous read | 28,924 / 28,926 | 4,885 / 4,888 |
| Item hash backward reads | 0 | 0 |
| Immutable file-span count | 3 | 3 |
| Physical mask patch count | 75,664 | 10,966 |
| Later cut options adjacent reads | 152 / 166 | 53 / 63 |

The entries in the mask directory still advance often: just 4,227 / 1,160 item requests start at the same patch index as the previous one. The promising change is an advancing, private item-hash cursor that can reseek at excision boundaries or discontinuities, not a generic mutable shared ReaderAt or a whole-file buffer. The later cut phase has real reversals/overlaps and stays unchanged. This is geometry, not time.

First harness lacked an import; second used an invalid artificial K0. Both are preserved as harness diagnostics, not fixture rejections. The corrected test uses the actual production CLR profile (default K0, Auto 12), and independently verifies original bytes. [Sources and method](PLAN.md), [input manifest](input.tsv), [receipts](geometry.log). MA571 tests the private transfer above canonical MA564.
