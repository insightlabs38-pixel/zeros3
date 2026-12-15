# MA4038: qualify packed ephemeral CLR spool runs

Use one temporary file for completed sorted runs and bounded
sections for its readers. Keep the scratch data file, 512-run
limit, run wire encoding, stable comparator, and 4 KiB per-cursor
buffer unchanged. Copying neither rewrites a merge pass nor
reduces the per-cursor buffer charge. Test high descriptor
fan-in, no-spill, section boundaries, short-section refusal and
cleanup, actual managed lifecycle, normal/race, both Linux builds
and exact inverse with one producer stamp. Independent of the
index trim and the direct-first-run write.
