# Tight 96 KiB staging holdout

MA2737's 160 KiB budget never exercised input-byte backoff. Repeat
the exact same corpus/builders with a 96 KiB stage cap. Require the
compressed input-byte arm to hit at least one atomic deferral, then
find a viable smaller input-byte bound and finish. The two-source arm,
unbounded atomic deferrals, no staged residue, and all 64 exact reads
remain independent positive and negative controls. No engine edits.
