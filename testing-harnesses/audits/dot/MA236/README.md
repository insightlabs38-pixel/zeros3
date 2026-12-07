# MA236: Reclaim packed addresses, not logical page identities

**PROMISING offline preview.** Obtain exclusive native writer and
reader leases, verify all live snapshot roots, then commit removal
of dead *locators* before discarding any physical bytes. Inspect
known slab files on resume, even if the published registry no
longer mentions a slab. This test does not weaken the existing
whole-root proof or add a production GC path.

With two disjoint 640-object page cohorts, an ordinary old-root
expiry removed eleven locators and punched one aligned run:
98,304 → 57,344 allocated bytes, no survivor rewrite. An existing
reader lease blocks reclamation. A missing committed slab refuses
before any metadata change.

**Counterexample:** initial retirement tested whether a digest was
live, rather than whether this slab still owned the live mapping.
Reintroducing a historical snapshot under a fresh ID writes eleven
new loose pages. The original logic pinned an otherwise obsolete
slab (12,288 B remained). The corrected check makes the slab's
currently committed locations authoritative. The restored 156,994 B
portable snapshot remains exact while the old slab disappears.

The repeat also stages a fully retired registry before any physical
cleanup, then resumes: zero newly forgotten locators, one orphan
slab removed, zero allocated packed bytes. Both corrected paths
passed with the race detector. The staged orphan is a process-state
fixture, not a filesystem power-loss claim.

See [reproduction](REPRODUCE.md). Next assess lock hold time,
verified-union cost and scalability. Do not make live maintenance
default on a corpus this small.
