# MA1446: exact COVER alternatives in the real cold-pack staging path

Three trainer arms, three native cold-pack cohorts and four bracketed repetitions. Every one of the 36 fully verified packs was byte-identical to its cohort's stock pack. Two older public source releases exercised 1.36–1.40 MB dense training samples; a controlled mostly-incompressible cohort kept the dictionary cap over 64 KiB but trained on just two eligible records (64 KiB).

On the sparse cohort, the guarded sparse trainer cut median whole staging allocation from **40.1 to 24.2 MB** and staging wall time from **81.0 to 58.3 ms**; it won all four paired runs. This is the first end-to-end check of the sparse advantage, but the cohort deliberately forces a rare input shape. Establish natural frequency and another holdout before recommending a production gate.

On dense cohorts, the large packed-table arms took the same code path and produced identical output. Their wall timings diverged enough to expose host noise, so the MA1444 kernel win is not a demonstrated broad staging speedup. No codec policy or format changed. The source hook is for this test only.
