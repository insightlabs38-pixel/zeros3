# LR481: point-GET cost of key-ranked manifest placement

Clone the same 2,400-object source into ordinary and key-ranked offline packs, preserving separate codecs and serving reads with the same qualified LIST/GET engine. All 3,584 timed signed full or 512 B range responses matched expected bytes/status, and both stores passed deep verification. The new LIST coalescer was off; only placement differed.

In a holdout of 800 single-chunk 4 KiB objects, 798 manifest/body pairs shared a pack in both layouts. The count starting within the same 4 KiB file page fell **534→0** and median absolute offset separation rose **1,411→325,113 B**. These are real file offsets, not observations about resident OS pages or cold physical I/O.

Warm timed GET outcomes were mixed: mixed-key whole GET median round p95 272→242 µs (6/7 faster), sequential whole 218→271 µs (3/7), and both range changes within ~3 µs. Equal allocation does not establish equivalent cold locality. This is enough to reject a blanket full manifest-first default; the next experiment compares small manifest/body tiles against both large LIST windows and point locality.
