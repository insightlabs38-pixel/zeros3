# DF196 state

- Status: ACTIVE (contributor slot 1; group DF196-DF199; DF199 integrates and qualifies).
- Owner token: df196-f2c0799b427b. Lease until 2026-12-26T01:07:32Z.
- Baseline pin: research/next 4493ff8df4b14060fd37820a410437efd07f589e (DF192-DF195 COMPLETE and INTEGRATED, all leases released), engine blob e687561ede6df4cdab74ffe2b3c47e942ab2922c.
- Predecessor slot DF192: READY 91bd703f, released, integrated in the pin. No recovery needed.
- Scope: **object versions for S3 clients** (section 16zs). The pin retains what every overwrite and delete replaces, but no S3 client can list, read, undelete, copy or
  expire such a version: `versions` and `versionId` are refused, and `zeros3 versions prune` needs the server stopped. Chosen over waiting reads for ordered streams, one commit for appends to several
  streams (DF143's ideas) and checksums returned on GET: those save requests, this makes retained state usable at all by ordinary clients.
- Invariant: a version ID is the manifest UUID of the state it names, so the ID given at PUT is the retained row's, survives a promotion and costs no byte more. Buckets that did not ask for versions
  behave as before. No new record type: every change is ordinary frames in one commit group.
- Baseline: the pin (whole history offline only), and a client that keeps versions as keys of its own.
- Seam: S3 dispatch, root commit group, history rows. No packs, volumes, trees, archives (DF197, DF198) and no cross-root transport (DF199); DF199 gets the bucket's flag to carry.
