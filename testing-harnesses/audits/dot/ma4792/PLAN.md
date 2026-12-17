# MA4792: retain archived digest in binary on live compact DELETE

Second independent live-delete lead: runRootCommits already holds
the 32-byte archive manifest digest. The current live compact path
allocates its hex string, then decodes the string for history and
again for compact journal serialization. Try carrying the trusted
in-memory digest through those two live phases, reusing the
existing precomputed namespace key. Keep all format fences,
JSON bytes and validation fallback with exact reconstruction of
the old hex, archive version ID/timestamp generation, journal
ordering, durable sync and replay checks. Do not adopt for
overwrite/restore before those paths are assessed separately.

Judge exact compact encoding and legacy JSON on identical inputs,
and signed 64/512 real DELETEs on fresh ext4 with current/history,
deep reopen and real frame growth in stock/candidate/stock
rotation under ordinary and race.
