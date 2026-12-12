# MA2390: clean mark-generation refresh for cached segment rent

On pinned integrated DF84/85, preserve a cached quiet-segment estimate only if its original journal and outside-journal event stamps match the complete current mark. The two stamps come from the start of that mark, before snapshot capture, not from after scanning. Segment identity, compression sample, rent formula, and durability are unchanged. MA2383 established direct and after-mark snapshot cases plus unchanged-mark reuse; run them against the cleaned candidate with the existing DF85 rent/restart/idle/merge checks and both Linux builds.


## Result

Producer-stamped source blob `ef90c343c685d70ed592c8f1d3a0a49d297c31c7`, on DF84/85 `1e8387833974f850320e4300b07b1a7cdcfc0d91`. The standalone patch reapplies without fuzz to that exact engine. Nine focused checks, four targeted race checks, and CGO-free Linux amd64 and arm64 builds passed. This is not a full repository suite or an ARM execution.

With a 349,436-byte active segment, the cached predicted gain was 12,884 bytes while its old data was pinned. Deletion before the mark, and deletion after the current mark (accounted for at the next mark), both repriced to 262,154 bytes. The eligible pass rotated that unchanged segment; subsequent maintenance reclaimed 357,300 reported file bytes without a restart. Those are reported file bytes, not measured filesystem allocation. A repeated unchanged mark did not alter the cached price. Exact surviving content, rent guards, idle deadline, incompressible wait and restart behavior stayed covered.
