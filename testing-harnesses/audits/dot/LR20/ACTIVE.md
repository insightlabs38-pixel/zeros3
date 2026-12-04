# LR20 active

The representation producer currently makes 256 KiB output pieces even for exact 4 KiB GET ranges, and copies producer-owned bytes before the buffered channel handoff. The caller's objectReader API does not declare that previous bytes become invalid on next, so unscoped recycling is not safe. Measure tail sizing independently from an explicit consumer-owned release path. A rendezvous/ack control can trade copies against queue overlap, without claiming zero-copy whole HTTP.
