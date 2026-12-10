# MA1133: portable standalone builds of the combined root patch

Compiled the exact qualified MA1132 source with its derived producer stamp, Go 1.27.0, `CGO_ENABLED=0` and `-trimpath`. Both Linux amd64 and Linux arm64 generated statically linked standalone executables; [types](raw/binary-types.txt), [source pin](raw/source-pins.txt), and [binary hashes](raw/binary-pins.txt) are preserved. ARM64 was cross-built, not executed. Native amd64 exact signed/race/producer tests are the separate [MA1132 receipts](../MA1132/RESULT.md). No deployment, tag, or other branch was touched.
