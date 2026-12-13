# MA2594: same-ETag holdout for DF88 directory commit recovery

Pin the read-only DF88 owner engine at section 2/4 checkpoint
`adcd1673739dbc18643f871a95ad4b886aa3256a`. Owner recovery tests
precondition misses on new and concurrently changed bodies. Test
an already-identical destination, for which a successful version
publication can leave the content ETag unchanged. Compare clean,
reply dropped after native commit and request dropped before commit.
Require exact bytes and exactly one new version for both files.
The HTTP interruption is injected into local, owned test fixtures.

Reproduced twice on the exact preview: clean and never-arrived
controls had precisely two versions (one prior, one new) for
both files. The forwarded commit with only its HTTP reply dropped
left three versions for each file in both rounds. The same ETag
and exact bytes were observed in every arm. The existing owner's
three ambiguity cases still passed; the red result is specific
to an already-identical destination and not a data-loss claim.
The receipt intentionally records test_exit=1 from those assertions.
