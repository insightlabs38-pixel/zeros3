# Selective packed staging for native in-memory authority migration

**Accepted independent native patch**, exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Exact candidate replay d57e73382c7b7ecad43ffbe9fc840fc89bbacff2. Successor233 and236.

For in-memory XD delta migration only, envelopes of at least 512KiB which qualify under the existing direct-pack admission policy use the already existing native authPieceSink, rather than staging every 32KiB component as an independent loose file. Small/nonqualifying candidates take the old path. Repair, import, other authority components and streamed writers are unchanged. Exact existing piece boundaries, per-piece SHA and order, cancellation checks, existing fault boundary, outer staging reserve, flush-before-proof/publication, and normal independently verified pack publication are retained. No new layout format or diminished proof.

Actual native migration on real ripgrep 14.1.1 and 15.1.0 ELF releases: admitted native 1,548,562-byte XD envelope, same exact SHA befc74507388cac3d242d87a1274a2c21a571cd1436fb30c02ec6d8748f58ba0, same 62 pieces, unchanged admission decision and plan. Stock zero packed, candidate all62 packed. Separate authentic ZeroS3 source-version migration produces the exact same small 32,030-byte envelope, four pieces and unchanged loose placement. Two ordinary actual migration trials per family, exact whole and multiple ranged requests / independent native authority proof / deep Verify, source close + exclusive native GC + reopen + exact reads and deep Verify + authority revert-all + exact and deep Verify. Final candidate race runs both full ELF lifecycle trials and requires packed placement. Additional candidate-only boundary lane uses real gzip literal envelope and deterministic local cancellation before and during uncommitted stage, injected I/O failure, then exact successful packed retry; no partially staged piece remains published in this bounded test.

| Large ELF migration | Stock | Candidate |
|---|---:|---:|
| Newly allocated regular files (two identical observed deltas) | 63 | 2 |
| Allocated file bytes delta | 1,634,304 | 1,564,672 |
| Normal migration wall (two trials) | 3.10 / 3.68s | 3.01 / 3.49s |

File/physical byte deltas from final instrumented stock and final race candidate lifecycle observations (not a wall comparison under race). Native end-to-end migration wall gains are modest and noisy because encoding/proof dominate. The physical-file count and storage-format benefit are strong, with the prior large component stage comparison demonstrating much larger isolated savings. No claimed universal total migration speedup. Normal source identity regenerated and DF45 compiled producer identity passed, exact byte replay. No broader authority/full/cumulative gate claim.

Reproduce exact owner with native.patch, listed tests and exact fixture hashes, Go1.27 GOMAXPROCS=2. Set ZEROS3_BACKLOG_239_ROOT to fixture root; run TestBacklogAuthority239Migration, TestBacklogAuthority239StageBoundaries, TestDF45ProducerIdentity. Set ZEROS3_BACKLOG_239_EXPECT_PACKED=1 for the actual candidate ELF lane, not stock. Candidate final race is TestBacklogAuthority239Migration/elf; normal includes small source. Independent 232 piece allocation patch not required.
