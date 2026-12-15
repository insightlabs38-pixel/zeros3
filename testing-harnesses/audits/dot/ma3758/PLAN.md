# MA3758: price the quiet-ticket fix on non-churning warm roots

The corrected MA3722 ticket logic buys a measured bound under churn.
Its added ticket also widens a resident root entry even when no
incarnation changes. Compare exact stock and the clean MA3752 build
if that patch qualifies. Keep the root and UUID corpus allocated
before measuring incremental read-cache heap. Check warm same-signature
lookups on 128 and 16,384 entries, both clustered and broad traces.
Interleave both stock arms and rotate executable positions.

Report the actual entry/key layouts, retained heap after forced
collection, signed-independent lookup time and exact returned
root identity with byte charge unchanged. No claim about end-to-end
signed latency or Go heap outside the measured cache.
