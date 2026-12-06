# MA165 qualification

Twelve native top-level tests passed, and the same twelve passed under
race (19.511 s). They include actual read ownership, preservation of the
upload after an unreadable pack, canonical multipart equality and existing
blocked-pack and verified-manifest controls. Actual native DEFLATE and
blocked records were built by the native repacker and the maintenance
proof path was checked separately. Six concurrent completions on the
same store passed the paired full-content digest check under race
(25.920 s across the full 2/6-worker panel). Exact patch reapply,
standalone vet and build passed. No full-suite or network claim.
