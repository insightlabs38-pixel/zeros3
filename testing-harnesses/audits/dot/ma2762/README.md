# MA2762: independent authority index projections

Two independent patches for engine blob
`fdb3c553890488ad1c9da2f38c94a96513e60944`. Each includes its own
official generated source stamp. Apply one at a time; if composing
regenerate the stamp and rerun affected qualification.

- `sealed-inventory.patch` (output `e279ce33192a203c93d4e60f12f414acac5402f4`)
  avoids two copied maps for grouped authority inventories with up
  to 4,096 legacy file names. It collects a single locked view and
  sorts after releasing the lock. MA2757 measured 52–54% less group
  listing allocation; 4,352-file legacy fallback remains intact.
- `sealed-regroup.patch` (output `25f3145ee86e54315549c2d158903d2d074cba8a`)
  checks only the legacy records' deciding bits, or returns when
  no legacy records need regrouping. It retains the caller's
  index refresh, byte validation, append and unlink sequence.
  MA2757 measured 59% less mixed regroup allocation.

Both reproduce exact published owner inventory, reports, reopened
authority records and physical group-file fingerprints in pure,
mixed and legacy controls. The short writer-tail holdout found no
repeatable regression with one listing per 64-publication burst;
see [receipt](PUBLICATION-RECEIPT.md) for timing scope and the
initial fixture miss. Each patch passed nine focused race tests
including lifecycle and producer identity, both Linux builds,
and zero-fuzz reapplication. No on-disk or protocol change.
