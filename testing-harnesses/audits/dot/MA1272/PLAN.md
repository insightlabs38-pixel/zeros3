# MA1272: measure live client heap with four simultaneous signed bodies

MA1252/1263 measured allocation, not live memory. Stage four separate
immutable single-PUT file bodies from the same client, with the ordinary
separate-process authenticated origin. Stop both transport paths only at
a test barrier before transmitting each signed body. With all four
bodies live, collect client heap after a measurement GC, release the
barrier and verify each complete origin digest. This prices a specific
bounded heap interval, not peak RSS, Go's file cache, or production
throughput. No product enablement.
