# F55 frozen plan (written before any held-out input was fetched)

Pin research/next d1a28c22c (engine ca04c184). Candidate f55-capture = patches/0001 (in-place QCOW2 and raw import,
`-into` next generation, writer skips extents it already maps) + 0002 (image recipes, exact QCOW2 rebuild through a zlib
deflate_slow emulation). Binaries: raw/binaries.sha256. Host: 4 vCPU, 15 GiB, ext4 on a virtio disk, Go 1.27.5,
qemu-img 8.2.2 (oracle and comparator only).

Development (seen): Ubuntu 24.04 minimal cloud images amd64 20261105/1124/1203/1211; app-state history
code/e2_appstate.py on 20261105, seed 1 (8 steps, fork after step 4 with 3 steps, 3 dense random steps).

Held out (fetched after this file is pushed):
- H1: Ubuntu 22.04 (jammy) minimal cloud images amd64, releases 20261130.1, 20261203, 20261210, 20261216
  (cloud-images.ubuntu.com, SHA-256 checked against the published SHA256SUMS).
- H2: Ubuntu 24.04 minimal cloud images arm64, releases 20261124, 20261203, 20261211 (other binaries; same builder).
- H3: app-state history by code/e2_appstate.py on the first H1 image, seed 2, 8 steps, fork after step 3 with 3 steps.

Arms: E1 (code/e1_releases.py): pin-new (qemu-img convert to raw, then `volume import`), pin-aa (A/A), pin-write
(H1 only, once), cand-new (`import -format qcow2`), cand-into (`-into`), cand-rcp (`-into` with a recipe, then every
rebuild); objects (each image file PUT through `sync`, once) for the cost of keeping image files exactly.
E2 (code/e2_capture.py): pin-write (`volume write -offset 0` of the whole raw), pin-aa, pin-new (once), cand-raw
(`import -format raw -into`), cand-ovl (qcow2 overlay made by qemu-img safe rebase, `import -format qcow2 -into`);
conventional comparators: sparse raw copies and the qcow2 overlay chain. Rounds: 3 for E1 and E2, arms interleaved and
rotated; nothing else runs meanwhile. Round 1 checks every generation against the oracle and settles each store.

Claims (a difference counts beyond max(10%, the A/A spread)):
- C1 capture of a release (E1, later releases): cand-into and cand-new wall below pin-new; device bytes written below
  pin-new by at least the staged raw image; no staging space. CPU is reported, not claimed.
- C2 storage: settled bytes of cand-into within 3% of pin-new's (same content; lineage adds map patches only).
- C3 exact images: a recipe at most 1% of its image file; every rebuild has the published SHA-256; keeping every
  image file exactly costs volume + recipes, at least 2 times less than the image files as objects. A producer whose
  clusters the emulation does not reproduce costs its compressed bytes (counted), never a wrong file.
- C4 app-state capture (E2): cand-raw wall per step at most half of pin-write's; store bytes added per step within 10%
  of pin-write's; cand-ovl at most cand-raw's wall.
- C5 controls: the dense random steps add about their 16 MiB each in every arm (no false sharing); every generation of
  every arm equals the builder's SHA-256.
Expected costs, to be reported: recipe import CPU (the emulation runs over every compressed cluster) and rebuild time,
the extra cost of `-into` over a new volume (block comparison), qcow2 overlay amplification on dense writes.
