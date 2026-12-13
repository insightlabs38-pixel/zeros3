# MA2839: exact raw40 rows in a native locator-build control

Take two verified native raw V2 packs. Price existing-width and raw40
rows inside one in-memory validation kernel with the same CRC-32C,
bounds, record contiguity and duplicate-digest proof. Before timing,
require both layouts to return every row from the actual native
parser and every location from the actual native locator builder.

Measure decode-only and decode-plus-native-locator separately. No
payload hash or real file I/O is timed. This is a direct consumer
control, not full native parser/reopen or production format support.
