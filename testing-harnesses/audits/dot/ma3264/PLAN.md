# MA3264: Audit concurrent misses in the DF97 verified-piece pool

DF97 single-flights decoded programs across deep-body proofs.
The shared verified-piece pool still does separate get/read/put
steps. Test eight distinct real pin bodies that each share one
physical CAS piece and have a different tail. Compare serial
proofs against independent parallel contexts. A test hook holds
each cold miss just before its actual read and counts those
storage calls, isolating concurrency rather than I/O scheduling.
Every complete body must pass the real SHA-256 proof; all pieces
fit in the pool. No throughput, wire-traffic, or new policy claim.
If the witness holds, price any raw-piece single-flight against
the existing failure and freshness contract rather than copying
the frame solution wholesale.
