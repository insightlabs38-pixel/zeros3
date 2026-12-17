# MA4780: exhausted overload is a different discovery answer

Controlled signed local sync with the real client. Permanent 429
and 503 versus true 404 compatibility fallback, and single recovery
faults as controls. Count discovery retries, unconditional object
PUTs and body sizes, and verify existing destination identity/history.
Compare narrow experimental no-fallback on exhausted 429/503 only.
Some third-party endpoints may return busy for capability paths but
still accept normal writes; do not change default interoperability
or roll into other callers without a policy decision. Keep this
independent of retry-count and Retry-After work.
