# MA3632: clean optional wide completion snapshot validation
Below 512 requested parts the existing implementation is
unchanged. Wide requests check the first 32 identities
and ETags before allocating, capture the same immutable
parts under lock, then check the remainder and sizes
outside. Order and commit/revalidation are unchanged.

Six ordinary, five runtime race, exact producer and both
Linux builds, forward and inverse. The 512-entry signed
validation fixture checks early, 32/33 and last mismatch;
failed completion leaves the same upload roster. Real
successful short completion and concurrent/reopen cases
also pass. MA3608 measures a separate legitimate signed
foreground load under controlled metadata contention, not
large completion throughput. An error just beyond the
preflight can cost more; keep this an optional alternative.
