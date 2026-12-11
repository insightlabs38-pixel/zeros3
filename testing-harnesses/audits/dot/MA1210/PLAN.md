# MA1210: restrict aligned joining to whole reads with budget headroom

Compare stock, unrestricted MA1202 aligned union and a conservative
variant. Guard zero remaining/disabled memory, partial manifest range,
unknown remote identity, occupied read-ahead, and merged charge above
half the memory page cache. A rejected window must fall back to the
original plan before dispatch. Compare all exact three archives at 2
and 64 MiB RAM cache with bundled/unbundled controls and origination
counts; count why the guard was reached. This is a screen, not a
production patch or WAN-latency result.
