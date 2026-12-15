# MA3900: clean small partial CAR output clips
Within the existing CAR range replay, a partial section clip of
at most 4 KiB assembles only its requested header/CID/payload bytes.
The original path remains for complete and wider slices. A full
CAS payload still goes through ordinary authentication and
declared-length checks before any clipped output. Writer call
granularity and error propagation are unchanged.

The clean native patch reproduced four public archive layouts,
signed clips and whole reads on three, all explicit component
width boundaries, and a one-write/error witness in ordinary
and race. Producer identity, both Linux builds and exact forward/
inverse are recorded. No authority routing, retained source slot,
memo or on-disk format change.

Independent MA3882 profiled 128 small clustered accesses: 10.66→5.42 MB
v1 and 10.74→5.50 MB v2, equal 36,935 bytes fetched. These combined
test lanes held cross-call source reuse constant; they are not a
signed throughput figure or proof that scatter improves overall.
