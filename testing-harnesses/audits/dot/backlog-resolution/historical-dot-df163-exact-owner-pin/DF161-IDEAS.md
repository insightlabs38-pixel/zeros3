# Ideas beyond DF161
1. **FUSE over io_uring** (Linux 6.14, off by default). Waking threads is most of the cost of small operations; per-CPU rings avoid it.
2. **A flush log for trees**, as DF149 has for volumes: one barrier per fsync instead of three with a root file. It needs a format and a fence.
