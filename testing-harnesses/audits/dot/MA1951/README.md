# MA1951: Qualify private region-feature workspaces

Scan single in-memory parts inline, with their exact existing
density cap. For larger graph targets, one serial pass can reuse
its streaming buffer; output retains scalar features, not buffer
slices. Multiple parts keep their earlier parallel behavior.

[MA1948](../MA1948/) measured 27–42% less CPU and about 31% less
allocated memory on 480 small-object scans per family. Three
33 MiB file-backed objects used 4.69→2.57 MB allocated in the
streaming phase, with no reliable CPU gain. This standalone
qualification passes 8 focused and 7 race tests, including exact
short reads and around the 32-byte, 1 MiB and 4 MiB boundaries,
and the actual B7 multibase apply, reclaim and reopen path.
Both Linux builds pass; arm64 was cross-compiled.
