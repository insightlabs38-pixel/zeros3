# Primary sources

- [Git pack format](https://git-scm.com/docs/pack-format). The index, pack body and reverse index preserve different order/address contracts; explicit versioning matters. Git's compressed payload layout is not a compatibility model for ZeroS3.
- [Linux EROFS core on-disk format](https://erofs.docs.kernel.org/en/latest/ondisk/core_ondisk.html) and [compressed extent documentation](https://docs.kernel.org/filesystems/erofs.html). Layout capabilities are explicit; compressed metadata and exact physical locators remain coupled even when logical extent identity is stable.
- Baron et al., [ACOS, FAST 2026](https://www.usenix.org/system/files/fast26-baron-updated.pdf). Metadata resolution, asynchronous verification and verified replacement are distinct correctness obligations. The size relationship measured here is from ZeroS3, not ACOS.
- [Amber-Store packstore v0.0.8](https://pkg.go.dev/github.com/amber-store/core%40v0.0.8/packstore). Immutable sealed files, self-describing footers and authoritative lookup differ from active segment recovery. This is supporting implementation context, not an independent performance comparison.
