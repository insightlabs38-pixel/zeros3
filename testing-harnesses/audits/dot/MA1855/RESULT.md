# MA1855: Qualify private scratch in both raw staging legs

Standalone DF79 patch that contains and supersedes MA1841/MA1838/MA1832.
The same exclusive offline hot raw scope now reuses one bounded buffer
in the existing serial path for 16–256 KiB records. Parallel windows,
pack targets and chosen layout remain unchanged. Writer copies are
synchronous at the buffer boundary. The serial/parallel scratch is not
passed to the publisher or final verifier. Ordinary fallback, hash,
budget, publication and retirement checks remain in force.

Zero-fuzz exact application and unchanged producer sums with one stamp.
Six focused tests, five race checks and Linux amd64/arm64 builds passed.
Actual 12 MiB target fixed/mixed/wide lanes copied exactly 576/576/288
records, produced multiple outputs, and returned byte-exact signed
ranges after reopen. The forced staged abort joined the in-flight
window; existing pipeline and durability tests also passed.

[MA1853](../MA1853/) measured the paired serial prototype on separate
sized fixtures. Do not sum that allocation delta with every earlier
component, or use the result as a throughput/peak-RSS claim. Overlaps
MA1831; for integration, combine code and regenerate one source stamp.
