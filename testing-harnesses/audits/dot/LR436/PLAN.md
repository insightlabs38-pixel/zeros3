# LR436: pressure-test the existing deferred-repack benefit probe on current packs

F27 measured savings from forcing fully live recompression on the older DF65/66 basis. Independently test the newer integrated DF69/70 engine: default live threshold, forced fully-live recompression, and the existing 35% MinBenefit screen. Same 8 MiB payload within each comparison, but vary compressible fraction and whether the easy portion is physically first, last or striped. Verify actual native on-disk sizes against full rewrite (not merely a sample estimate), pack charged/written bytes, and signed exact full/range reads plus deep Verify after reopen.

The existing screen probes a bounded prefix of live raw index records. Classify cases by full-rewrite realized savings rather than attributing exact layout in advance. Synthetic order controls, real native storage and ext4 pack allocation; no device-write claim, no automatic maintenance/default/format change.
