# DF198 state

- Status: ACTIVE. Contributor slot 3; DF199 integrates, qualifies and publishes.
- Owner token: df198-dd07afccf994. Lease expires 2026-12-26T02:03:37Z (renewed before expiry).
- Baseline pin: research/next 4493ff8df4b14060fd37820a410437efd07f589e (DF192-DF195 complete and integrated, all leases released), engine blob e687561ede6df4cdab74ffe2b3c47e942ab2922c.
- Predecessor slot DF194: READY, released, integrated at the pin. No recovery needed.
- **Scope: container images.** A registry for ordinary clients (docker, containerd) whose images are generations of a file tree: layers as tar files cut at their members, the exact gzip blob rebuilt from a recipe.
  - Gap on the pin (lab, dotnet 8.0.20-23, python 3.12.7-10): each release adds all its gzip bytes (79 and 45 MB); its plaintext adds 14-18 and 10-13 MB as DEFLATE, the recipe 0.04 MB.
    Nothing in the engine knows an image; F56's decoded views are not in the engine, and did not help retention.
  - Compared: versioned tables and arrays (Parquet, Zarr: DF172 and DF188 cover their storage); an HTTP cache for Bazel, Gradle, ccache (works as S3 objects or by DF175's form). Images have the largest measured residual and the most consumers.
  - Invariants: a digest is only ever answered with its bytes, proven at import and on every read; derived manifests (uncompressed layers, same image ID) live under names of their own; one push is one generation; nothing fetched is run.
  - Baseline: the registry's blobs as objects on the pin; controls: images without relation, zstd layers, layers of other compressors.
  - Seam: **section 16zt, route `/_zeros3/v1/images`, discovery `images`, command `oci`**. No store format or feature. DF197 and DF199 write trees online in general (16zs); this route only takes files that name their SHA-256.
