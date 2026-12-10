# MA1004: qualify compact executable symbol selection

Standalone exact patch on integrated DF65/66 `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`. Removes the unused function histogram and two redundant maps, retains one saturating exact count per hash, and short-circuits address-first comparator work. Previous collision/address resolution is unchanged. Expanded name symbols, table order, canonical stream and stored format are unchanged.

The MA1001 screen observed 42–48% lower isolated parser CPU and 49–51% lower allocation across four ELF/PE binaries, but only 2.9–4.3% lower allocation in complete construction; no full-construction latency claim. The independent clean patch matched the stock reference across 300 seeded sets and pinned stock root/body IDs across Go CLI ELF and Windows gofmt PE. Sixteen signed ranges, two full native reconstructions and the original replay-edge check passed.

Race-enabled producer/DF64 descriptor checks passed, and the tested source was exactly recovered by zero-fuzz patching. Standalone linux/amd64 and linux/arm64 built. No full-suite run or changed on-disk representation.
