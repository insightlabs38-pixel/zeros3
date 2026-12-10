# MA1111: standalone artifact controls for MA1106 (staged)

Build the exact zero-fuzz-verified MA1106 engine as standalone Linux amd64 and arm64 with pinned Go and no CGO. Record binary type and SHA rather than storing redundant binaries in the repository. arm64 will be cross-compiled, not executed on this host.
