# MA1859: Qualify worker-local raw scratch in deep verification

Standalone patch for DF79 close `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`.
Both the deep chunk-check pass and whole-object hash pass can reuse
one input slice per worker for local raw records. They still independently
read and check every record they checked before, and the whole-object
digest remains mandatory. The reader returns a private view that the
caller discards or hashes before reuse. Serving, remote/offloaded files,
compressed records and pack publication use their old paths.

Byte-exact zero-fuzz apply, unchanged producer sums, four focused and
three race tests, both Linux builds. Native local deep-report and signed
replay controls, serial/parallel equality, and the existing remote exact
stream/read-count control passed. No full suite claim.

[MA1857](../MA1857/) measures the separate raw scratch prototype
(80.08→4.85 MB total allocated in its 64 KiB data). That is not a device
I/O, peak RSS, or general service-throughput claim. The tested patch here
does not yet include the DEFLATE prototype in [MA1858](../MA1858/).
