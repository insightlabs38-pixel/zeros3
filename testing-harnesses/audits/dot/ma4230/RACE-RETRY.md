# Isolate native metering from signed server cleanup

The first race run identified a test-only data race. A signed response
could reach client EOF before the server's deferred source close; the
next measured direct range temporarily installed a package-global
observer, which the finishing handler could read and invoke. This is
an issue in this fixture's instrumentation, not a new production
engine race. The producer engine bytes are unchanged.

Each layout now measures all native pairs before issuing any HTTP
requests, and the global observer stays unset through all signed
pairs. Both signed cache budgets still run. The retry verifies and
retains the completed ordinary receipt; only the race phase uses
the corrected fixture. Before finishing, require identical
native measurement rows and matching typed/ext4 layout geometry.
