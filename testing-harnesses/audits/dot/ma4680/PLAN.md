# MA4680: avoid building unused fork chunk descriptors

Against exact DF121/122, compare the engine's existing per-entry descriptor decision
with a test-only twin that consults the same authenticated served manifest but does
not expand the chunk strings until a fork needs to write. Missing sources,
known-different destinations, already-equivalent IfUnchanged, and empty-object
responses must stay exact; missing destinations and reruns keep identical records.
Rotate stock/candidate/stock through a real stored 12 MiB multi-chunk object.
Use a real 4 KiB object as an independent small-object control.
Run DF121 and DF122 owner cases ordinarily and under race on the unchanged engine.
The experiment does not replace the production function.
