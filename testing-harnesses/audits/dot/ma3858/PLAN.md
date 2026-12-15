# MA3858: request-local single verified extent between seeks

Test returning a verified, bounded last-chunk buffer to the next short
CAR or flat Concat read on the same authority body. Preserve fresh
locator snapshots and descriptor closing each time. No shared cache,
extra reads, or check bypass. Immutable returned bytes retain their
existing digest-key and declared-length check. Compare stock, narrow
guard only, and guarded reuse on varied direct reads, a small scattered
trace, and a tightly clustered fragmented control. Measure retained
capacity separately; this is not a fallback or a production port.
