# MA4744: idle descriptor limit after a burst

The stock pack FD cache can temporarily overcommit while every
entry is busy; trimming on a subsequent miss leaves an idle burst
resident if no miss arrives. Compare stock versus a test-only trim
on final release, with real open files, 0/1/4/16 limits, 80 simultaneous
borrowers, opposite and concurrent releases, refcounts and eviction.
Count actual descriptors still readable rather than only map length.
Measure next-hot opens too: strict idle bounds can give up warm reuse.
This is scoped to serving/worker handles, not a process FD hard cap.
