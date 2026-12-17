# MA4804: current CLI lifecycle with the exact readiness candidate

Both nine-test process lanes passed using the exact published
MA4798 candidate and verified DF123/124 test executables.
HTTP idle INT/TERM, second signal, in-flight PUT/GET, missing
and bad TLS files, authenticated HTTPS and presign, and TLS
peer replication passed. The race lane instruments the test
harness, not the reused CLI child. No new binary was needed
to expand these controls. This is targeted coverage, not the
entire owner suite.

The first lane was blocked at an actual 507 free-space
admission refusal. After lookups of exact binaries, reclaiming
only rebuildable Go compiler cache under the serial locks
restored headroom. The real admission floor was unchanged.
