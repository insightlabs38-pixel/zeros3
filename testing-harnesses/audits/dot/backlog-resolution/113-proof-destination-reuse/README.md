# MA47-01: reuse the consumed whole-proof destination for cold probe output

Independent DF135 owner 6a8f18084021014b79f5b379c56c77554baa746e / engine 09f279f0e8ef237400e423185b922abaf96ff9e2. The existing proof path has consumed its ordinary 256 KiB caller-owned destination in synchronous output writes and whole SHA-256 calculation before starting independent cold probes. Reuse only a correctly shortened slice of that same destination rather than allocating a fresh up-to-4 KiB buffer per probe. Each cold probe still makes its own native scan context and uses the original verified resolver, offsets, lengths, and accounting. No proof result, reader state, cached validation or stale data is reused as authority. Native whole proof hashing and synchronous Writer semantics remain unchanged.

## Matched native evidence

Construct actual physically stored pin pieces over pinned original ZeroS3 source bytes (1, 127, 4,096, 4,097, 65,536 and 1,048,576 bytes), use native proof overlay and synchronous bytes.Buffer output. Separately ingest four historical source versions and run actual native global AuthorityOptimize; three real committed delta records then undergo the same independent proof. Every stock/candidate row matches form, original size, SHA, fetched bytes, probe-fetched quantity, probe counts and exact original output. Four ABBA processes provide 27 exact proof rows each. All completed owned-store deep verifies pass.

The direct eliminated allocation for a 1MiB pin and 32 probes is 131,072 bytes/call and 32 allocations (first stock/candidate 5,967,856 → 5,836,784 B, nearly the exact allocator difference). For three probes that is about 12 KiB; an 8-probe large actual delta avoids 32 KiB in a proof that otherwise allocates roughly 30 MB. Zero-probe and short-body controls preserve the same proof and quantities. CPU/wall is noisy; no whole-optimizer speedup claimed. Benefit is narrow but removes unneeded per-probe output allocation without new retained capacity or a policy change.

## Disposition

Accepted as an independent narrow allocation improvement. Final compiled producer identity, normal/outer-retire and targeted race receipts pass. No format, publication, verification or probe-count semantics changed. The existing io.Writer contract is synchronous and does not retain the caller's slice; whole output is already complete and SHA already compared before the slice is reused. Every actual probe uses the fresh independent native context. Recompile exact current-owner bookkeeping rather than using a cumulative patch.

Reproduce with Go 1.27, prior historical source inputs, both common test files and compiled producer identity helper. Set ZEROS3_PROOF113_ROOT and run TestBacklogProof113. Code and matched raw receipts preserved.
