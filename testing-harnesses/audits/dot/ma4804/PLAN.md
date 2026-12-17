# MA4804: broader CLI readiness controls without a full rebuild

Use the exact already-tested DF123/124 fixture executables and
the exact MA4798 candidate CLI; package tests are unchanged and
buildZeros3Binary explicitly supports its prebuilt CLI override.
Run real HTTP idle/active shutdown, second signal, invalid TLS,
authenticated HTTPS/presign and peer replication. Run the ordinary
and race-instrumented fixture harnesses. The child itself is the
same ordinary CLI tested by MA4798; do not call this a race-built
CLI or a change in its usual coverage.

This is a separate request/operational compatibility check,
not a rerun of the original readiness witness. Restored binaries
must match the published build artifact SHA before execution.
