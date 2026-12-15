# MA3970: bounded sparse projection, independently qualified

Clean from pristine DF108/109. Small scopes store only populated
hash nodes. Grow into the original dense shape before committing
more than 128 populated leaves; dry-run never promotes, and large
initial scopes remain dense. The logical fanout, keyed placement,
root, signed verification, and branch/wire bytes are unchanged.

Six independent dense-reference parity controls (both hint widths,
dry-run, delete/add, dense-growth and live branch parity),
randomized projection and real signed replication. Four ordinary,
three race, producer stamp, Linux amd64/arm64, and exact
forward/inverse. [MA3960](../ma3960/README.md) prices the isolated
constructor, not full signed latency. MA3972 tests cold/warm
signed cache transitions in the actual endpoints. Keep the
independent hint-digest candidate out of this patch.
