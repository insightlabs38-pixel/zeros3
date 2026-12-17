# MA4736: separate grouped-read buffer lifetime and hash traversal

A first grouped-read prototype reduced verified read calls but spent
extra allocation and did not reliably save wall time. Compare stock,
one reusable bounded span with verification then whole hashing,
the same span with each already verified payload immediately fed
into whole SHA/MD5, and a second stock control. Restart the entire
quiescent fixture verification on stock if a fused-group check fails,
so no partial hash is released. This is a test-only ext4 experiment;
no assumption about concurrent pack retirement or signature semantics.
