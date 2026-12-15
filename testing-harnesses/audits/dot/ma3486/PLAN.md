# Combined signed-stream buffers under concurrent peers
The standalone wire-sizing and verified decoded-scratch changes affect
one receive path, so qualify their precise composition rather than
assuming that individual tests commute. Require the real receiver to
admit 16 simultaneous signed streams, each carrying one maximum
decoded compressed member and a distinct raw member. Hold each
sender after the first member, then release together. Verify all 32
stored values and the existing signed prefix, resume, invalid-frame
and producer identity witnesses in ordinary/race and both builds.
No sender-auth checks or persistence rules change. The independent
bulk scratch patch MA3463 is not part of this combination.

MA3487 separately requires a signed stream whose second body has a valid compressed
encoding of wrong equal-length content. Reused output must still pass
expected SHA-256, keep only the first verified body, and permit an
exact valid retry. Existing failure rules and signer are not modified.
