# DF148 frozen plan (written 2026-12-23T11:08:22Z, before any run on a held-out trace; those were built, not measured)

Engine: zeros3.go 9b26e7344e5dc4a9913ff0fc77d634b91c98600a. Pin engine: de6605d6. 4 vCPU, 15 GiB, ext4, Go 1.27.5.
Bounds chosen on development data (raw/dev.txt): extents of up to 64 KiB, nodes of up to 256 rows, patches up to 1/4 of a node, rests
of extents stored again at 1/4, folds of 1/4 of a full overlay, 2048 audited nodes per mark.
Development: dev-go (ext4, Go 1.23.0 > 1.24.4), dev-sqlite (sympy 1.12 > 1.13.3 as rows), dev-rand4k, dev-seq (synthetic).
Held out: ho-django (ext4, Django 4.2 > 5.0 > 5.2, 16 generations), ho-mplfs (ext4, matplotlib 3.7.0 > 3.9.0, 10), ho-mpl (SQLite rows of the
same trees, 25), ho-entropy (256 random incompressible 4 KiB writes, 20; the no-reuse control). F46's builders, trees no earlier study used.
Arms: pin, new, pin again (A/A), interleaved, 3 rounds, one process each; once each: 64 KiB and 4 MiB block objects with a snapshot per
generation (RBD's layout), qcow2 with internal snapshots, sparse raw copies.
Scale (synthetic): 4, 16, 64 GiB fully mapped, 200 commits of 1 or 256 random blocks; marks after such commits.
Claims:
- C1 map bytes of 256 random writes on a fully mapped volume at least 3 times fewer, p95 commit wall not above the pin's.
- C2 settled bytes, all generations and head alone, not above the pin's on any held-out trace beyond 3%, and at least 10% lower on the ext4 and SQLite ones.
- C3 commit CPU per trace within 15% of the pin's (or lower); import CPU not above.
- C4 idle mark CPU at 64 GiB at least 3 times lower.
- C5 every generation equals the builder's SHA-256; verify -deep clean.
Expected costs, to be reported: cold and warm 4 KiB reads (a whole 64 KiB chunk is verified), full scans of patched maps, slack of extents.
A difference counts beyond max(10%, A/A spread).
