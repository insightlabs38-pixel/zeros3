# MA4676: merge actual tiny native packs before offload, without a new format

MA4664 found that offloading individual tiny pack identities into the
same remote bundle still increases local ext4 allocation. Compare
coalescing four or all 32 original packs before the existing offload.
Build and verify the original packs as immutable scratch files; for each
replacement batch read and hash the old records, publish one native
merged pack inside the test store, price copy-before-release overlap,
and remove only the old disposable scratch files. Compare verified
remote object and exact reopened records, retained stub plus sidecar
blocks, and a 32 KiB control. No live repack/retirement/default claim.
