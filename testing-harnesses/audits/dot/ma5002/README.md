# MA5002: exact duplicate runs in the protected-root union

From pristine DF123/124, coalesce only identical checked ID/size rows at
union finish, with bounded comparisons and ordinary fallback. All roots
are fetched and validated against their own digest, manifest and registry
binding before merge. A distinct row or size retains original stable
earliest-root semantics. No change to deletion, required authority,
minimum grace, fail-closed handling or on-disk format.

Five unchanged signed backups plus one changed generation gave six actual
protected runs and two distinct exact arrays. Owner reads matched 66 bodies;
restoring an earlier protected backup returned all 72. Protected remote
payload was kept during collection. Five normal/race groups (including
fail-closed and corrupt/missing-root tests), two focused retire-all
controls, both Linux builds and exact patch/inverse all passed. The prior
normal phase was reused on scratch recovery without recompilation or
repeat tests. Large allocation gains are MA4994's isolated union result,
not a whole backup/collector throughput claim. Do not stack stamps.
