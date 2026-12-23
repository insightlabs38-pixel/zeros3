# F47-I1: coded captured backup generation

Independent owner DF135 `6a8f18084021014b79f5b379c56c77554baa746e` / engine `09f279f0e8ef237400e423185b922abaf96ff9e2`. Apply only the earlier independently accepted [F47 protection patch](../057-pack-protection/changes.patch) to this owner for the experiment, as that isolated patch supplies the native pack-column encoder and verified column reader. No cumulative integration or new engine patch is involved.

## Native experiment

Ingest three authentic canonical ZeroS3 source gzip revisions and 200 ordinary small objects. The native authority planner packs the archive, and the closed source is structurally verified. Use the actual managed-backup stopped-store capture primitive and inventory grammar to create a complete scratch image, verified with checkBackupImage against the original inventory SHA-256.

Build a separate experimental generation: three sealed native packs protected as 4+2 exact columns across six declared logical directories, plus the original inventory and all nonpack files/directories in three replicas. Every source pack is verified using the native pack verifier before native F47 coding. This generation is not submitted to the managed registry, nor does it alter the original capture.

| Quantity | Measured bytes |
|---|---:|
| Captured store files | 2,112,417 |
| Native sealed packs | 2,081,022 |
| Nonpack files | 31,395 |
| Exact captured inventory | 1,452 |
| Coded generation, incl native catalogs, columns and replicated metadata | 3,235,107 |
| Actual coded filesystem allocation | 3,416,064 |
| Three full copies of file/inventory logical bytes, comparable two-loss tolerance | 6,341,607 |

The coded generation occupies 51.0% of the three-copy logical baseline, including replicated catalogs and full original inventory. This comparison is logical-to-logical; compare physical allocated bytes only with a measured physical full-copy control. The source is deliberately pack-dominant (~98.5% pack bytes), so no claim is made for metadata-heavy layouts. Encoding all column and metadata content measured roughly 23 ms wall and CPU in this small local capture.

## Exact restore evidence

For all 15 pairs of unavailable logical directories, the recoverer is passed only the surviving domains, loads their catalogs and one surviving metadata replica, and reconstructs each pack through the native verified column reader into a new image. No original captured pack is read during reconstruction, and no original image is deleted or modified. Every pack's native physical identity is verified; the entire reconstructed image is then checked using the **original** captured inventory identity (45e04054…eacb9a). Reopen the image through the actual native store, run deep verification and re-read all three original canonical bodies exactly. All 15 combinations pass, with restored-image verification and body reads roughly 1.9–2.7 s wall per pair. The exact inventory also covers the 200 small objects' persisted state.

The directories share one cloud device; simulated logical omission is not evidence of independent physical failure domains, distributed consistency or remote availability. Metadata copies are exact files of the stopped capture, not a registry-publication proof. Native protection catalogs are verified internally; a real publication protocol must bind the chosen generation and catalog identities under its own capture fence. The prototype's column reader retains decoded slices during a pack reconstruction; large remote archives need bounded streaming accounting.

## Disposition

Promising held architecture, not yet native managed backup adoption. Evidence supports a future independent integration of the managed capture/registry generation with immutable protection set identities, durable ordered publication, release/GC/retention ownership and explicit independent destination policy. Extend the physical/pricing panel to metadata-heavy stores and multiple histories, then test interrupted publication/restore through the actual registry. Preserve original backup readability. Do not infer cloud-provider independence from same-device directories.

Reproduce with Go 1.27.0 and the exact owner plus unit057 independent patch, both test files here and historical corpus from unit093. Set ZEROS3_CODED107_ROOT and run TestBacklogCoded107. Complete native raw receipts preserved.
