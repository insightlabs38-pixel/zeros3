# MA4050: factorial test of the two clean signed ZN7 read changes

The standalone caller-destination patch saves a duplicate
output-sized allocation. The standalone 256 KiB carry policy
eliminates repeated authenticated windows on multipart internal
reads. Do not add savings arithmetically: test stock, carry,
destination, and both on the same pristine owner with rotated
rounds and actual signed ranges, after both standalone builds
have qualified. Match exact bytes and work counters within each
cache-matched pair; tiny requests must not retain state and
the four-request ordinary/race control must remain exact.
No merged production patch until the combined path is measured.
