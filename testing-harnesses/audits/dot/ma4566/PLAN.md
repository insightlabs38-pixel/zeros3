# MA4566: reuse the bounded peer body reader for manifests
On closed DF119/120, the new repair manifest fetch grows io.ReadAll while
the peer already sends exact Content-Length. Reuse the existing bounded
reader only on successful replies, with a 1 MiB cap on upfront capacity
and the same digest check. Compare real signed file-backed manifest
serving for small, known, unknown and larger response lengths. Measure
process allocations (local server and client combined), not WAN time.
The duplicate caller-side SHA is deliberately left untouched.
