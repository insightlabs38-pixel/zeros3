# MA4362: checked directory-discovery implementation on held-out release topology
Extract only the two already-known walk functions and owner row
type into a stand-alone Go test; the changing runtime remains
identical without compiling the entire engine. Materialize empty
regular files at all 29,126 CMake source paths from the verified
release archive, without unpacking/executing its contents. Recreate the same
relative tree on /tmp and the checkout filesystem; compare within
each root because absolute path lengths differ.
Complete file-list and order equivalence at ordinary/relative root
forms, six interleaved native rounds and race. This tests actual
host directory names in a public archive, not app data, disk-cold
or signed whole sync throughput.
