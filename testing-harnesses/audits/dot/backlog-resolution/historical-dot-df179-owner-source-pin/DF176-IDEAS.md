# DF176 ideas (beyond the mission)

- D176-1 **Persistent dirty bitmaps.** qcow2 can hold named bitmaps of what a guest wrote since a checkpoint. With one, the active state of a file in use for weeks could be a base again. Needs a writer that keeps them (qemu's `block-dirty-bitmap`) and rules for when one may be trusted.
- D176-2 **Clusters over the wire as they are.** A compressed image reaches a server decoded, 3 times its size. An edit that carries a compressed cluster, decoded by the server, would send the file's own bytes once; the server could also check the rebuild.
- D176-3 **zlib-ng.** Fedora's images are written by it. Its level 6 is another matcher (medium), a function of the content as well; whether it depends on the CPU's hash instructions decides if it can be replayed.
- D176-4 **qcow2 files as S3 objects.** The same rebuild inside an object's representation (B10 splice, one segment per compressed cluster) would serve images that users PUT, without a volume.
