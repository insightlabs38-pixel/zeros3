# MA1195: qualified serial move verifier workspace

**Selected as an allocation patch, not a throughput claim.** On integrated
DF69/70, the CLI's serial applied move owns one reusable copy buffer plus
a separate verifier workspace. Verification retains at most 1.5 MiB for the
batch, detaches the reader from each file after use, and is not retained
after return. Generic verification and move callers use no workspace.

Both normal and race runs passed all six focused groups: 32/256 raw packs,
16 recompressed packs, alternating wide/tiny proof and early callback
termination, existing-target adoption, crash cut points, ordinary tier
lifecycle and producer identity. Each run checked 18 signed ranges,
exact ordered plan items, no-op retries, and deep Verify after reopen.
Copy/sync/rename/checksum proof and producer keys remain unchanged.

The DF69/70 patch includes the previously qualified MA1181 copy reuse.
The add-on is for an existing MA1181 application. Both apply with zero
fuzz to their named source and produce exactly the same Go file. MA1190's
256-pack cumulative allocation changed from ~173 MB to ~79 MB on top of
copy reuse; MA1193 isolated the verifier and confirmed lower allocation
in every tested shape, without making a migration latency claim.
