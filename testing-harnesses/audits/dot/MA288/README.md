# MA288: reconcile the audit chain with closed DF47

The selected audit overlay through MA286 was replayed onto the exact closed DF47 source, not active work. DF47 close is 7c4bd2447118b2b93a13da7f05a547a4d17e5515; its raw zeros3.go SHA-256 is 470f6612c0fcc1ef38f19cd246567481fe62288344d4965e71a424d1b7947e10, matching the developer's producer record. Reconciled source SHA-256 is 19baf36cd93989ae4025d8afaa05af2588d1368ad2dfced52b10ab16b78e6786.

A three-way merge surfaced two textual conflicts in one parallel staging closure. DF47 now uses carried(sum) to verify and preserve the actual codec, logical size and payload. The existing audit overlay independently separates stage workers that own a reusable source-pack reader from those calling a plain reader. Composition retains worker-local source handles, attempts the exact DF47 carry in both branches before reading, and preserves the ordinary exact fallback. Serial staging already merged with the same carry call. No weakening of DF47's live-content coverage rule, byte proof, test predicates, or retired-source lifetime.

The new deterministic dispatch test drives both parallel fallback variants with 136 carried and 13 independently encoded records per variant (four workers). It checks exact stored DEFLATE bytes, complete logical data for every result, and that only the selected fallback lane is used. Existing DF47 tests exercise kept, refused, corruption and interruption paths; the exact old DF45 producer check also remains valuable after reconciliation.

This commit publishes an overlay and reproducible evidence only, not a change to the project's development or stable branches. [Reproduction](REPRODUCE.md).
