# MA2823: independent counted cold-carry family patch

Port only the measured family classification from MA2821. Remove the
diagnostic control from production, and move the exact original grouping
into a test oracle. Compare the original/candidate grouping across small,
empty, heavily fragmented, dictionary-less, and threshold boundaries.
Test native dictionary keep/recompress controls and plain/preset/raw carry
under normal and race execution. Regenerate source metadata and verify
unchanged producer closures. Do not claim a full-maintenance speedup;
the isolated measurement is in MA2821.
