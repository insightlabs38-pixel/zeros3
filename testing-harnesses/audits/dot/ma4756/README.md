# MA4756 complete: corrupt group responses fall back without changing output

Local signed mock endpoint changes one time-of-read response,
not the underlying remote store. A bad grouped header and a bad
payload each caused one authentication fallback. The actual
offline repack produced the same canonical pack, signed bodies,
proof and grace/collection outcome in all four cells normally
and under race.

Eight live contiguous records fetched 114,688 source bytes in
four stock GETs; clean grouping fetched 49,280 in one. Each
corrupt-response case read 163,968 bytes in five GETs: it paid for
the entire returned group, discarded it, and then did the stock
work. Record integrity stayed exact. This control is distinct from
MA4752's immediate 416, which returned no payload bytes.
