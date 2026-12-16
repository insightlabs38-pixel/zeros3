# MA4200: preserve successful log receipts across the promotion gap

The audit's serial shell already checks exact command/input fingerprints,
log digests, and the runtime no-tests warning before reusing a phase.
A process interrupted after command success but between moving the final log
and committing its digest marker must repeat a phase even if all output is
intact. Add an optional atomic pending proof binding the exact input,
successful log digest and same-directory attempt basename. Reuse only if
one of the exact canonical/attempt files remains and passes the original
no-tests guard. Rerun otherwise. This is a harness-only prototype, not a
production/campaign switch, power-loss guarantee, or a way to bless partially
run Go tests. Run smoke cuts with an inert fixture.
