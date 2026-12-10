# MA1007: qualify bounded decoded-window ghost FIFO reuse

Standalone exact patch for integrated DF65/66 `097a411a83bf7e7a323ddc16d3c9f05e929b0b40`. Replace front slicing (which repeatedly consumes spare capacity and reallocates after saturation) with a fixed rolling head. Membership, insertion/removal order, eviction, exact full-window CRC checks, admitted bytes and cache policy remain unchanged. No window size or other route changes.

MA1003 rollover screening cut allocated bytes 98 → 23 MB over 550,000 controlled touches; under-capacity and short signed traffic did not show a comparable gain. This clean patch followed an independent shift/append oracle for all 196,000 pre-seeded and rolling decisions, including final FIFO order, and passed on two held-out stock ELF/PE tools. Both complete images, 240 timed-scope signed ranges and 192 concurrent native ranges were exact, with actual admitted/hit/direct routes exercised.

Scoped race and producer/DF64 descriptor compatibility passed. Zero-fuzz reapplication, exact tested source and standalone linux/amd64 and linux/arm64 builds passed. No full-suite run or general latency claim.
