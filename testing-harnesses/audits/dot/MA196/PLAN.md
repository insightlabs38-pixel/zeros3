# MA196: Fuse fresh lookup construction without paying for merges
Test four table/filter loops on exact locator rows. Preserve table
boundaries and every Bloom bit, including degenerate prefixes. The
candidate fuses only fresh resident builds above 262K rows and must
leave reused/OR merge paths identical. Qualify whole OpenStore timing
on true native packs at million-row scale and controls around the
threshold; do not promote a phase-only improvement if the open
pipeline does not support it.
