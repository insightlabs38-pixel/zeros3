# Restore cheap early exit in wide detached completion
Follow MA3590's lock win without copying all remaining
pointers before checking cheap early request errors.
Validate the first 8 or 32 ETags/presence entries under
the same lock before capturing the remainder. Size checks
must still run after every identity/ETag check. Price the two
hybrids against unbounded-detach and independent stocks,
valid and early/late error positions, no signed throughput
claim. Force the candidate logic on small real signed
completion/replace/race controls to prove the same pathway.
