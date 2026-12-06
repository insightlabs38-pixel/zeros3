# MA204: forward-check the audit overlay against closed DF45

The working audit ledger still starts at frozen DF44. Re-read
`research/next`: DF45 closed at `04e574d75f2e31a0f1464b2a0b60e07f5e52aa6a`.
DF46's active claim pointed at the same engine bytes, not a newer closed
source. No development branch was changed.

Static declaration comparison: DF45 added 2 and changed 12 functions;
none of the 12 overlapped a function changed by the cumulative MA202
overlay. The MA203-patched stack also merged without conflicts. This
did **not** establish compatibility: clean DF45 passed its producer guard,
while the composed MA202 and MA203 sources both failed it. A Go/types
matrix over DF45 plus MA194, MA197–MA203, identified **C, O and P**
as the changed producer identities. The shift was present by MA194
within the encoder/price closure; the later tested locator/remote-cache
steps did not add identity changes. Do not assume a patch-local file
merge proves stable cache keys.

The official generator changed exactly the three corresponding entries in
`rgProducerSums` and no other bytes. No guard was weakened, no cache evasion
was added, and no whole-store purge is needed for this repair. The exact
carry-forward composition and table-only patch are in code/ and patches/.

Raw merge SHA-256: `9188ee2cf7dd0e21bdfd241368cd8d8a2a3867d09797e8d1ba24100b974282b7`. Repaired composition SHA-256: `2c2b04ccdf991cffcb339bec88a7bfa23f63e5f3b72eb8375c5ae932300b1a76`.

**Real cross-build cache:** The clean binary filled 18 option entries
and 8 shortlists. On the same store, the repaired binary missed all
18 old options but kept all 8 shortlists. On its second open, all
18 new option entries hit. The exact graph hash was identical across
all three runs and matched cache-off. This is one deterministic native
multi-family store, not a whole-project or long-running upgrade claim.

**Qualification:** Official guard and five DF45 behavior tests passed
(5.512 s). DF45 reuse/invalidation/admission, DF21 locator lifecycle/stale
pack, and DF23 disk restart passed under race (61.873 s). Standalone,
single-file vet, and reapplication of the table-only patch passed.
