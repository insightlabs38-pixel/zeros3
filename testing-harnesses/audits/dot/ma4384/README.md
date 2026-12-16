# MA4384: large SQLite one-shot root receipt
On the frozen DF117/118 owner, a genuine SQLite database with a large stored
node roster was ingested and read through signed local HTTP. Four tiny signed
GETs selected the instrumented one-shot arm; the wide signed control did not.
All returned bytes match the source, in ordinary and race runs. Over twelve
fresh direct reads at each position, total Go allocation fell
415,776 to 210,432 bytes on each early/middle control and 346,656 to 141,312
near the tail. This is process allocation during the local read loop, not source bytes, RSS or an end-to-end time
claim. Same-call repetition previously reversed the CPU comparison. The
instrumented harness is not an engine patch; MA4390 stages the clean stand-alone
candidate without the activity counter.
