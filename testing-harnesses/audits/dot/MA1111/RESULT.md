# MA1111: standalone builds of the exact cumulative MA1106 source

Pinned Go 1.27 produced statically linked Linux amd64 and Linux arm64 executables with CGO disabled. Source was checked against MA1106's independently reapplied SHA before building. [Build fingerprints](raw/binary-pins.txt) and [binary types](raw/binary-types.txt) are preserved. This adds compile portability evidence; arm64 was not executed and no new timing claim is made.
