# MA4844: progressive growth limits waste on a refused small tree

Exact signed 1,500/5,000/24,000-row replies and exact refusal of local
over-declarations in ordinary and race. Every refused descriptor still
gives no portable frame; measured capacity is the internal partial slice,
not data returned to a reader. Four rotated arms: stock A, reserve once,
progressive at cap, stock B.

| Ordinary case | Allocation MB A / once / progressive / B | Note |
|---|---:|---|
| Valid 1,500 | 4.984 / 4.984 / 4.983 / 4.984 | Guard inactive |
| Valid 5,000 | 17.300 / 16.055 / 16.424 / 17.300 | Both below stock |
| Valid 24,000 | 83.327 / 75.454 / 76.929 / 83.327 | Once saves another 1.48 MB |
| 1,500 present, 32,768 declared, refused | 1.249 / 3.961 / 1.445 / 1.249 | Internal capacity 1,954 / 32,768 / 4,188 / 1,954 |
| 5,000 present, 32,768 declared, refused | 4.569 / 5.765 / 4.356 / 4.569 | Progressive bounds early waste |
| 24,000 present, 32,768 declared, refused | 22.667 / 15.564 / 17.039 / 22.667 | Both candidates eventually reach cap |

Ordinary wide timing was mixed. On 24k under race, progressive beat
neither both-control pair (0/3; elapsed median 878 ms versus 496–530 ms),
while once beat both in 2/3. No default. A promising follow-up is to
derive a bounded allocation hint from the already digest-checked root
child counts, then reserve once only if that hint matches the declaration
and the normal walk accepted at least 1,024 rows. Use it only for sizing:
keep the actual child counts, ordering, final digest, and errors unchanged.
