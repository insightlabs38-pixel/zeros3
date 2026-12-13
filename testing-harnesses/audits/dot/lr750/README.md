# LR750: reduce verification bookkeeping without weakening evidence

- [Advancing Data Integrity in Linux, FAST 2026](https://www.usenix.org/system/files/fast26-gupta.pdf), §§4–6: XFS and BTRFS apply protection information in different paths. Their gains/losses depend on the work replaced (BTRFS checksum-tree traffic versus added XFS protection) and direct versus buffered I/O. We cannot substitute block PI for per-object SHA or assume a result for remote object storage. The relevant question is which repeated metadata structures Verify actually consumes.
- [XFS Online Fsck Design](https://cdn.kernel.org/doc/html/latest/filesystems/xfs/xfs-online-fsck-design.html), §§4.5.3, 4.5.5: internal metadata validation, cross-checks, and externally pageable scan scratch are separate. For ZeroS3, retaining evidence of the rooted manifest checksum is distinct from materializing an index for later GC. XFS's cached-buffer rule is not equivalent to ZeroS3's required same-pass late-read damage detection.
- [GogetaFS, FAST 2025](https://www.usenix.org/conference/fast25/presentation/pan): eliminating a duplicate metadata mapping can matter even when hashing is fast. GogetaFS changes persistent metadata architecture; MA2561 instead prunes two ephemeral post-validation outputs only when a consumer cannot use them.
- [RubikFS, FAST 2026](https://www.usenix.org/system/files/fast26-huang.pdf), §§4.4–4.5: the content grouping and startup-hotness partition solve different problems. LR751 and LR752 evaluate the separable dictionary hypothesis with real release controls; no new format or trace-free claim about hotness.

## Exact source translation (DF86/87 close)

`reachabilityScanOpts` first compares the decoded manifest SHA to
each root's stored digest. It then records UUID membership,
the UUID→digest map, and later constructs a digest table for
protecting live inline manifests. An exhaustive read-only scan and
Verify callsite walk shows Stats, GC, maintenance and the live-set
wrapper consume such indexes. Verify needs the validated UUID
membership but neither digest index. MA2561 removes the two
outputs only for Verify, retains the same reads and checks, and
exercises normal inline indexes separately. Comparator and late
errors are unchanged.

MA2562 removes another non-evidence expense: the deep representation
pass already uses a directory snapshot to skip roots that were not
present, so sorting and reserving entries before that filter is
unnecessary. Keep both directory-error paths and exact diagnostic
order. For genuinely massive connected stores consider paging only
the order/temporary plans, with working-set and scratch-file bytes
measured separately. Do not trade off bounded scratch against more
data I/O without an exact signed/physical benchmark.
