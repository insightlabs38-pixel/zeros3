# MA417: isolate canonical temporary files between optimizer graphs

**Qualified native and race candidate, not selected.** Canonical temporary files are scoped by planning manifest identity rather than a content digest alone. Validate both the temporary manifest UUID and the full content digest on lookup. Registration occurs only after the graph prepared the needed CDC option. Each graph removes just its own mapping on teardown; persisted identities and representations are unchanged. This is an in-process lifetime improvement, not a change to publication or permissions.

The direct native test constructs two graph owners of identical plaintext into independent temp files and reads one through the ordinary object reader and random-access manifest reader while the other closes. Each graph resolves its own file; surviving bytes are exact. The test passed three race-detector repetitions; B8 canonical cross-format, DF30 canonical cache and DF45 also passed. No throughput claim and no measurement of concurrent canonical-planner frequency. Gate a port on deterministic outputs and transaction safety under actual simultaneous optimizer passes before selection.

Reproduce on MA411 with candidate.patch and the included test; go test -race -run '^TestMA417IndependentCanonicalOwners$' -count=3 -v.
