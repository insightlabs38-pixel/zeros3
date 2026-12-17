The first compile stopped before tests because a local allocated-byte
counter shadowed Go's bytes package in the new signed readback check.
Renamed only the counter; all fixture sizing, signed comparisons and
stage caps remain the same. No ordinary or race test receipt to reuse.
