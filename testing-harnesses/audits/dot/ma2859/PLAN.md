# MA2859 — Bounded identity reads for many distinct persisted packs

MA2854/57 target the binding data structures; first-resolution file
identity has its own per-file opens and reads. Compare stock serial
identity, staged serial, and 2/4 stateless readers over sorted distinct
native inventory. The workers may read a frozen identity cache but
must never mutate it. Apply verified results in original order only
after joining workers. An ordinary remote stub or duplicate/error
path must remain on serial behavior in any follow-up patch.

Charge result storage, dispatch, join, and identity-cache mutation,
price CPU and wall separately, and require exactly the stock identities
and sizes for all 4,096 native pack files. Fresh identity with OS cache
warmed is not cold-disk evidence. No production bind change.
