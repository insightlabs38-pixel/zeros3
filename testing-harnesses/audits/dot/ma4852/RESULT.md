# MA4852: use checked root count to qualify one reserve
After the normal root page digest matches, use its bounded child-count
sum only as a sizing hint. Still wait for 1,024 actually seen rows and
keep the original complete tree/portable SHA checks. Exact signed bytes,
same over-declared-count errors, and the matched-root late missing
page refusal all passed normal and race.

| Case | Ordinary allocation MB: stock A / once / root-gated / stock B |
|---|---:|
| Valid 1,500 rows | 4.985 / 4.985 / 4.985 / 4.985 |
| Valid 5,000 rows | 17.293 / 16.047 / 16.047 / 17.293 |
| Valid 24,000 rows | 83.325 / 75.451 / 75.451 / 83.324 |
| Refused 1,500 rows, 32,768 declared | 1.250 / 3.962 / 1.250 / 1.250 |
| Refused 5,000 rows, 32,768 declared | 4.562 / 5.757 / 4.561 / 4.562 |
| Refused 24,000 rows, 32,768 declared | 22.664 / 15.562 / 22.664 / 22.664 |

Race wide valid allocations similarly 83.79→75.92 MB. The 5,000-row
root-gated arm beat both elapsed controls 3/3 in both lanes; the
24,000-row arm only 1/3 in each. No broad speed claim. A matched root
doesn't authenticate that every later page is present: with one missing
page, all modes refused at the same position, while the once/gated
slices had capacity 5,000 and stock only 1,396 in the fixtures.
The hint avoids *early mismatched-count* reservation but not this
remaining bounded failure cost, and can allocate more on a long
already-doomed mismatched read than unconditional reserve-once.
Good allocation candidate for separate clean qualification, not rollout.
