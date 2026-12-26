# DF196 state

- Status: **DF196_READY** (contributor slot 1; group DF196-DF199; DF199 integrates and qualifies). Report: README.md.
- Owner token: df196-f2c0799b427b. Lease RELEASED 2026-12-25T23:43:35Z; renewal stopped.
- Baseline pin: research/next 4493ff8df4b14060fd37820a410437efd07f589e (DF192-DF195 COMPLETE and INTEGRATED, all leases released), engine blob e687561ede6df4cdab74ffe2b3c47e942ab2922c.
- Predecessor slot DF192: READY 91bd703f, released, integrated in the pin. No recovery needed.
- Scope: **object versions for S3 clients** (section 16zs). The pin retains what every overwrite and delete replaces, but no S3 client can list, read, undelete, copy or
  expire such a version: `versions` and `versionId` are refused, and `zeros3 versions prune` needs the server stopped. Chosen over waiting reads for ordered streams, one commit for appends to several
  streams (DF143's ideas) and checksums returned on GET: those save requests, this makes retained state usable at all by ordinary clients.
- Invariant: a version ID is the manifest UUID of the state it names, so the ID given at PUT is the retained row's, survives a promotion and costs no byte more. Buckets that did not ask for versions
  behave as before. No new record type: every change is ordinary frames in one commit group.
- Baseline: the pin (whole history offline only), and a client that keeps versions as keys of its own.
- Seam: S3 dispatch, root commit group, history rows. No packs, volumes, trees, archives (DF197, DF198) and no cross-root transport (DF199); DF199 gets the bucket's flag to carry.
- Candidate: commit 8daca2dcb53548258e5641d7e2fed94ab980d1e5; zeros3.go 24f486fbd50d17e30227ef68bf73d3838c43fc4a, zeros3_df196_test.go c90b4d76b6c5fcce246537b5186f37773ade96c4. The commit after it holds only this file.
- Also changed: S3_COMPAT.md, STATUS.md, README.md, docs/{ARCHITECTURE,OPERATIONS,ZEROS3_PROTOCOL}.md, srcmap.py (one row), fixtures in zeros3_df55_test.go and zeros3_df68_test.go (raw/tests.txt says why).
- Taken: section 16zs, store feature `objectversions`, field `versioning` of journal record type 1, `Versions` of the checkpoint's bucket row.
- Not regenerated: source map lines, rgProducerSource. Not run, by assignment: scripts/validate.sh fast and authority.
- Remaining obligations: none.
