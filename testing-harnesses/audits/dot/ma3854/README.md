# MA3854: clean bounded executable exception-window hint
When a parsed table contains at most 16 exceptions, retain a small
sorted serving hint and account for its added bytes. Skip the original
map lookup only when the interval of possible operand locations
contains no exceptional position. The map remains authoritative for
hits and unchanged when a hint is unavailable. The on-disk executable
table and target/offset handling do not change.

Actual Go compiler and PE fixtures reconstructed exact code and archive
bytes with the hint active and unavailable under ordinary and race.
The existing lifecycle, producer check, PCLN race check, Linux amd64
and arm64 builds, and exact forward/inverse passed. MA3824 separately
measured sparse lookup counts: compiler 69,300→5,404 and PE
69,608→15,738 in its branch-only experiment. Not signed endpoint speed
or a claim for wide tables and no cursor experiment included.
