# MA4734: exact verified adjacent packed reads

Test-only primitive for quiescent, immutable hot raw records. Read
exactly adjacent spans up to 512 KiB; validate every expected header,
length and digest before hashing any payload into the whole SHA and
MD5. On a grouped failure, use the ordinary per-record engine path.
Do not assume liveness or pack stability in live production. Use
actual ext4 medium/large hot raw fixtures plus a small control, hold
the same serving FD and scratch path in the reference arm, and report
measured calls and input bytes separately from physical device I/O.
No route or checksum policy change.
