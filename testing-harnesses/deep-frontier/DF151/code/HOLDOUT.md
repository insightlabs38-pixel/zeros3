# Held-out comparison: rules, fixed before the inputs are read

Development used the Go source tree and one ext4 image. Inputs here, regular files only, from the host's own packages:

- **py**: `/usr/lib/python3.12`, then the store's bucket is synced to `/usr/lib/python3.13`; two snapshots; a full bundle and a changes-only delta.
- **node**: `/opt/node22`, one snapshot, full bundle.
- **big**: the files of at least 4 MiB in `/usr/lib/x86_64-linux-gnu`; full bundle. The adverse case: few files, so fsyncs cost little.
- **vol**: an 8 GiB ext4 image filled from `/usr/include`, then two generations of changed 1 MiB ranges; full bundle and two incremental ones.

Arms, interleaved, three rounds, `sync` before each run, warm page cache; medians:

- `pin`: import the bundles into a new store, then `snapshot export` or `volume export`. Run twice a round (A/A).
- `new`: `bundle extract` from the same files.
- `new-tar`: `bundle extract -tar -` into the system's tar, then `sync -f`.
- `tar.gz`: GNU tar and gzip of the same tree, unpacked, then `sync -f`. It checks nothing but gzip's CRC.
- live store: `snapshot export` by the pin and by the new engine, and `cp -r` of the source with `sync -f`.

Measured: wall, CPU of the process tree, largest RSS, bytes written, and the peak of what the run leaves on disk besides the result.
Every result is compared with the source (`diff -r`, or `cmp` for images). A claim needs every run of `new` to be
outside the range of both `pin` series. If `big` or `vol` is more than 10% slower than the pin, that is reported as a cost.

Online: a server under four clients that read a 10 KB object and one that writes it; latency for 8 s alone and 8 s while the py
snapshot is exported again and again, by tar and by bundle. The pin cannot export while it serves.
