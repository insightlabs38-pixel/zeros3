# MA1196: isolate the first peer eviction inside a whole-object prefetch

Instrument actual make-room and post-write eviction calls, including
current charge, slot size, charge after eviction and threshold. Compare
stock and unchanged MA1194 split against a split leaving exactly one
more free slot. This tests a threshold explanation, not thread safety
or a hard physical capacity claim. Repeat each exact signed peer,
prefix and tail trace for both archives and caps. Keep demand, RAM,
on-disk proof and checking unchanged.
