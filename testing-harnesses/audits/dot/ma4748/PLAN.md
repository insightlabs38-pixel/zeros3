# MA4748: geometry-priced direct range replay for remote carry

Test-only raw record read experiment, not a production repack.
Small exact DP and independent cut enumeration select contiguous
ranges up to 128 KiB by payload bytes plus a configurable per-GET
equivalent (0/4/16/64 KiB). Use live source offsets from real sealed
offloaded pack after signed remote transport and local expiry.
Fetch only from the selected immutable body, verify every header
and SHA-256 and compare exact bytes. Report actual GET requests
and bytes for contiguous versus spread retention; timing, WAN
estimates and authority publication remain out of scope.
