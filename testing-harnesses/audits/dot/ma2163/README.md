# MA2163: Validate a generation without retaining decoded arrays

Full authorizations and checks remain. The experimental generation query verifies the complete record and CRC, reads all shape and length fields and checks the content identity, but does not retain pin/delta piece IDs or sketch/base arrays. This is not a partial checksum or a shorter validation. Controls compare untouched stock, the same new parser with full detail, no retained detail, and bounded exact slice sizing with full detail. Both legacy and grouped records include a real native 64-piece delta, small/wide pins and a native representation.

| Actual grouped record | Generation-only allocation | CPU | Full-detail exact sizing allocation |
| --- | ---: | ---: | ---: |
| 1-piece pin | 0.912× | 0.943× | 1.000× |
| 64-piece pin | 0.340× | 0.505× | 0.680× |
| 64-piece delta | 0.338× | 0.248× | 0.682× |
| 4,096-piece pin | 0.210× | 0.348× | 0.456× |
| Native rep | 1.000× | 0.907× | 1.000× |

Allocation medians over seven pairs. The legacy wide pin generation query is 0.211× allocation; grouped/legacy representation controls show no meaningful reduction. The full-detail sizing step is independent and works without changing APIs. All modes verify exact generations and byte-for-byte normal reads after reopening. The publication holdout is needed before claiming this saving on durable writes; never expose a partial record to a caller that expects payload details.
