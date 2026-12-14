# MA2875 — Qualify exact dense descriptor reservation by itself

MA2870 and MA2873 measured exact allocation savings on the
qualified dense fence, including 6.5% at the default 1.114M-row
workload, without relying on workers. Reserve exactly the number
of already validated descriptor accounts after row accounting.
This does not change the chosen descriptor order or the eventual
append ownership rules (the final dense pack slice was clipped
previously). Do not include partial-load combination or workers.

Strictly compose against the known MA2864 stamped engine, and
produce both a clean combined patch against the original pin and
the exact incremental patch. Require dense cap proof, signed native
reopen, race, producer identity, and both Linux builds.
