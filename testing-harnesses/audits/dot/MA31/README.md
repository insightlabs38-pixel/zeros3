# MA31: structural builds and Merkle traversal

**Source**: tested DF37 `d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356`. Reviewed lines 60813–62670, Merkle kind through representation candidate probing. The real corpus includes the pinned project Git tree, nested TARs, CLI-produced Zstd frames, and two ELF executables. [Method](METHOD.md) · [Reproduce](REPRODUCE.md) · [Coverage recheck](RECHECK.md).

| Independent candidate | Measured effect, five alternating pairs | Decision |
|---|---|---|
| Remove decoder's duplicate verified SHA map | Real-tree SHA-256: reconstruction 2.04→1.59 MB allocated, paired −15%; reach 2.72→2.26 MB, −19%. SHA3 reach uses owning sections and showed little change. | Select. |
| Reuse at most 64 KiB builder payload scratch | Real-tree full plan/proof allocated −15% for either SHA-256 or SHA3. Paired time −7% and −14%; generated smaller case time mixed, allocation −10%. | Select: staging borrow stays within one builder. |
| Read ELF64 sections in bounded stripes | Actual Git/Zstd ELF ReadAt calls 41/32→2, same requested bytes. File partition time −85%/−82%. Stress ELF 8,194→130 calls. | Select for parser; no claim that the full build gains that percentage. |
| Source-scoped Merkle read-ahead | Stored CDC scan −15% on both hash families, but full builds paired +6–8%. Wider in-memory scope also failed the full-build gate. | Do not select. |
| Prove directly archived preorder before skipping discovery | Stored SHA-256 build: 73.1→60.6 MB allocated; counted calls 71,140→53,356. Paired −14% with 3/5 faster, not a stable broad latency win. | Keep separately; exact pre-order and DAG receipts, wider retention validation pending. |
| Validation-only + native SHA digest reuse | SHA-256 wide scan 73,266→35,761 allocations and −23% paired time with direct-only gating. Small full build did not reliably improve; broad arm penalized SHA3 in this screen. | Preserve direct-only and broad versions; not needed in core patch. |
| Fixed-width owning keys; omit empty child stack slots | Fixed keys cut allocations but not B/op, and SHA3 whole reconstruction slowed in all pairs. Sparse stack offered no useful improvement. | Keep rejected ablations. |
| Reuse a Zstd unit buffer | Real source files used 0.49–0.56% fewer allocated bytes; time was mixed. | Reject for now; parser work dominates. |
| Avoid duplicate unframed TAR child digest | Same recipe bytes and zero/nonzero-padding routing, but 1.6 MB nested TAR showed no consistent time gain. | Preserve non-selected proof variant. |

The file/current source names in logs use numeric Merkle tags (for example, “SHA3” is tag 3 / SHA-256). Signatures, SHA checks, range geometry, native IDs and persistent bytes are unchanged. No new format, config flag or third-party dependency; no claim of a reduction in stored bytes. Comparisons are single-process on Linux amd64 with the pinned Go toolchain. Allocation bytes are not peak heap/RSS.

**Verdict: EFFECTIVE.** The combined `dec,scratch,elf` [patch](patches/selected.patch) applies to the tested DF37 pin. On the real-repository Merkle input with an in-memory source it allocated 20% less under SHA3-256 and 25% less under SHA-256; paired build times fell 6% and 11%. On the separate 2.51 MB store-backed input, seven paired fixed-five-operation runs found:

| Store-backed planned build and proof | Allocated bytes per operation | Paired time | Faster pairs |
|---|---:|---:|---:|
| SHA3-256 (owning sections) | 73.45→64.46 MB | −11% | 6/7 |
| SHA-256 (direct graph) | 70.65→57.99 MB | −16% | 5/7 |

The shorter SHA-256 run had 2/5 faster and a slower median; both tapes are included. Large allocation savings survived both runs. Actual full ELF file-backed planning time did not improve reliably; the parser improvement is genuine, but the rest of ELF construction dominates it. No durability, throughput at saturation or whole-engine storage benefit is claimed.

**Qualification:** identical raw outputs, recipe SHA, dependency order, exact shared DAG roots and reader contracts; 14 affected top-level suites, including signed HTTP transcript, owning graph after pruning, shared nested objects, ELF overlaps, codec seek ranges and reserve accounting. Eight top-level race tests and 39,665 valid-input ELF fuzz executions passed. The selected source rebuilt from the clean diff and built standalone. Original incomplete fixture preflight receipts are preserved as setup diagnostics; the successful native runs used the exact pinned assets.

**Handoff:** integrate the three selected changes separately if desired; native scoped read-ahead is not selected. Keep direct preorder separate for real revised-DAG histories, and question the inherited owning-section cost rule next. No protected branch edits.
