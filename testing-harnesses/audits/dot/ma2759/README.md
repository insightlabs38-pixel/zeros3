# MA2759: capacity hint for exact sealed-group reload

The seal's checked entry count lets the reader reserve up to
8,192 entries. All decoding, validation, storage format, and
fallback behavior is unchanged. The native diagnostic alternates
stock and hint, six pairs per shape, and reopens every file eight
times per run.

- At 320 record frames (8 KiB target, three sealed groups):
  1.44→1.20 MB allocation, lower all six; elapsed and CPU mixed.
- At 14,720 record frames (256 KiB target, five sealed groups):
  64.1→50.4 MB allocation, lower all six; paired median CPU
  ratio 0.839 and elapsed 0.877, each five of six.
- Every live record, explicit tomb, and exact inventory digest
  matched all 24 runs. Timing is index reload, not full-store
  open or cold-media I/O. Keep the at-most-8,192 limit.

MA2764 checks 1 MiB groups and whether reusable seal read storage
adds value. These files preserve the diagnostic, not a production
patch; separate sealed qualification follows the default-size test.
