# MA3956: exact one-stamp metadata verifier memory composition
Only run after independent MA3948 and MA3952 ordinary/race, both
Linux and exact inverse complete. Compose decoded key allocation
and reused archive input frame from the pristine engine, never
stack standalone stamps. Ownership is the interaction: readers
must not retain a frame view before it is reused for another child.
Exercise each fixture independently plus canonical real checkpoint,
portable snapshots and producer. Excludes prefix changes (mixed
short-path results), dictionary reset, page read batching and the
synthetic postorder verifier. No additive CPU or allocation claim.
