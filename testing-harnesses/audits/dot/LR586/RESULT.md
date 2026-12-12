# LR586: learn from grouped I/O without changing the authority reader

[AITurbo, FAST 2026](https://www.usenix.org/system/files/fast26-hao.pdf) derives storage plans from grouped I/O. This test borrows only grouping geometry: arrange authority metadata reads by existing native file/offset, check the same frame/identity/record conditions, and return exact answers through original inventory ordinals. It is not a comparison against the paper's distributed storage system.

Pinned DF79 engine `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`, 16 KiB grouped records in a healthy native store with 768 pins, then 384 after ordinary expiry/retirement. Compare digest-order single reads, file-order single reads, and bounded 64 KiB windows with 256 B or 4 KiB gap limits. All 56 readout vectors exactly matched stock; surviving bodies checked separately. Seven rotated four-arm passes per fixture.

| Stage | File calls stock → 256 B gap windows | Returned bytes | Elapsed ms | Allocated bytes |
|---|---:|---:|---:|---:|
| Dense, 768 records | 768 → 5 | 75,944 → 75,944 | 0.624 → 0.340 | 284,864 → 321,088 |
| After expiry, 384 records | 384 → 4 | 38,006 → 50,354 | 0.314 → 0.189 | 139,728 → 190,576 |

File ordering alone did not improve the phase. Larger gap limit offered no advantage in these fixtures. Windowing reduced call count, but post-expiry returned more file bytes and both arms allocated more bytes. File calls aren't physical I/O. This test uses a stable snapshot in a scratch store, so it does not qualify the live shared-reader path, nor does it measure whole stats. Continue with compact ordinals, a sized buffer and a fragmentation holdout before any production proposal.

No engine patch. Add the test to the pinned full Go package; `go test -short -v -count=1 -run '^TestLR586GroupedAuthorityMetadataReads$'`.
