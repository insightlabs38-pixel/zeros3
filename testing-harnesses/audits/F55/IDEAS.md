# F55 ideas beyond this audit's scope

1. **Recipes as representations of the image object.** A recipe is an ordinary object that names a generation; it does
   not hold it, and GET of it returns the recipe, not the image. As an authority representation kind (members: the
   generation's chunks by range, recipe as residual), a GET of `bucket/ubuntu.img` would stream the original file with
   its own ETag and SHA-256, reachability would keep exactly the chunks it needs, and `volume delete` could no longer
   break it. Needs the representation reader to run the zlib emulation per cluster (24 CPU-s per 550 MiB here).
2. **Residuals for other compressors.** Clusters the emulation does not reproduce stay literal (their compressed bytes).
   zlib-ng (Fedora, RHEL 10), other zlib levels and zstd QCOW2 clusters could instead keep the engine's existing exact
   DEFLATE IR (repIR: 3.5% of the stream on these clusters, measured in code/zeros3_f55irlab_test.go.txt, but 2 MB/s
   to encode) or zstd replay (Z3-25) as their residual. Worth it only once such images are in a real workload.
3. **Incremental image export.** The reverse of `-into`: a QCOW2 overlay of generation B over generation A (the changed
   map rows between two generations are cheap to find by node digests), for a hypervisor or an RBD-style export-diff
   consumer, and with 0002's emulation, compressed overlays that QEMU itself would write.
4. **Dirty bitmaps and VMDK stream-optimized images.** QCOW2 persistent dirty bitmaps (libvirt incremental backup)
   name the changed clusters of a full image; VMDK stream-optimized files (zlib grains) are the other common cloud
   image format. Both fit the same import and recipe path.
