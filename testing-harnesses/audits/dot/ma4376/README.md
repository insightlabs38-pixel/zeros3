# MA4376: cold-only SQLite roster decision survives the controls

Same 4,096-node generated roster, 64 requests per arm and five
rotated process-CPU pairs. For fresh calls, the first-node case
falls 17.65→1.34 ms and last-node 17.75→0.43 ms, all five; both
allocate 25.49→0.305 MB. With one reused call, the map pays once
and wins: first-node 1.26→1.67 ms, last-node 0.54→0.85 ms.
No broad branch. Exact ordinary/race read and declaration checks.

Only a demonstrably one-shot range that does not reuse a cache
window warrants trying this on a real database. MA4384 exercises
that selection and signed controls on the frozen newer owner.
