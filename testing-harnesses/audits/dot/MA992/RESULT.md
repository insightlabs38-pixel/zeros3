# MA992: qualify split canonical executable writes

Standalone exact patch for integrated DF65/DF66 `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`. The canonical writer submits normalized image bytes and the unit table sequentially to the same file and SHA-256 writer. The original append had to copy the complete normalized image. No format, selection, normalization or decoder changes; partial output still prevents construction from completing.

The MA990 screen measured about 22–23% fewer allocated bytes in executable construction on stock Go ELF and Windows PE. Here, independent stock Go linker ELF and Windows assembler PE fixtures passed two full native reconstructions, 16 signed ranges (raw header, code/crossing, tail), and an independently derived SHA-256 of the concatenated canonical stream. No timing claim transfers from MA990.

Race-enabled functional and producer/DF64 descriptor compatibility groups passed; standalone linux/amd64 and linux/arm64 built. The patch reapplied with zero fuzz and matched the tested source byte-for-byte. The producer stamp was regenerated in the native test and no unrelated source changed. Run `run.sh` on the verified integrated baseline, with the test at `ma992/source/ma992_test.go`. No full suite run.
