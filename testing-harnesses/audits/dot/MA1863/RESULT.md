# MA1863: Local raw and DEFLATE deep verification scratch

Standalone DF79 patch including and superseding MA1859's raw-only scope.
Private deep-check workers can supply one stored and one decoded slice
for local independent DEFLATE records. The caller still verifies every
read and then discards or folds the decoded bytes into the whole-object
digest before reuse. Serving, remote/offloaded records, other codecs
and staging/publication use unchanged paths. The DEFLATE permission is
explicit and only set by the two private deep-verification worker factories.

Zero-fuzz exact application and unchanged producer output sums. Four
focused tests, three race checks, and both Linux builds passed. Covered
native exact local healthy receipts and signed ranges for both codecs,
serial/parallel equality, and the existing remote streaming/read-count
control; no full-suite claim.

[MA1858](../MA1858/) separately measured the DEFLATE prototype (82.46→5.29 MB
allocated and 204.9→137.7 ms median CPU for its 64 KiB native fixture).
[LR609](../LR609/) saw no change in charged backing reads for raw scratch.
Do not infer device I/O, process peak RSS or general speed from allocation.
