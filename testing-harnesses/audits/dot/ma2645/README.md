# MA2645: real native envelope pressure, not an artificial byte cap

Set a 200-object native window. Seed the destination with
shared 65 MiB content using the actual copy path, then
replicate 200 tiny, different sources into it. Duplicate
source chunks are not needed on disk for the existing
destination objects. Compare the negotiated narrow
projection with unmodified full descriptors at the
engine's actual 16 MiB metadata envelope limit.

Require exact object bytes and one prior version at every
key, no ordinary point fallback, and count signed calls,
returned response-body bytes, actual over-limit responses,
and how many native commits were needed. This is a specific
large stale-destination case, not generalized wall time.

Both focused lanes preserved exactly 200 rows and their
prior versions. The full descriptor peer returned one
over-limit reply and completed two native chunks of work:
3 describes, 2 native commits, 18,272,632 destination
response-body bytes. Projection fit all 200 in 1 describe
and 1 native commit, returning 86,319 bytes and no over-limit
or point requests. No per-lane wall-clock claim; the tested
projection itself already has race evidence in MA2644.
