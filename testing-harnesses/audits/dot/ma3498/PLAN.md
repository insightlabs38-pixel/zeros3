# Avoid intermediate bucket XML rows and timestamp strings
The existing handler already uses a byte-exact append encoder.
Keep the one-write success boundary and existing escaping. Compare
direct from bucket entries, bounded capacity pre-size, both and
unchanged output separately. Existing lock scope is identical in
all four arms; this does not stack the detached-sort trial.

Match encoding/xml for empty names, escaping, unusual timestamps
and signed normal complete bodies (64 and 4,096 isolated entries).
The large fixtures prepopulate only the map to isolate serving;
durable edits and reopen are in MA3484/MA3494. Include process-wide
allocation and timing so any scratch benefit is not inferred from
the implementation alone.
