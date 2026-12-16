# MA4152: selective existing recode control narrows need for eager publication

Ordinary/race on small native Pythia history agreed on 7 arms, 28 payload inventories,
all block totals and pack rewrite accounting; actual journal file length can differ.
Current signed bytes before a follow-up recode, signed output after it and direct
archived controls are checked. Exact engine pinned to DF110/111.

- Raw candidate after exclusive reclaim used **2,076,672 B** total ext4; its 18 model
  records held **1,575,067 B**. Explicit full recode brought resident model payload
  to **744,110 B** and total ext4 to **1,241,088 B**, versus CDC **1,445,888 B**.
  Full recode reads 2,362,937 measured logical B and writes 1,227,278 pack B.
- Immediate representation-only trial compressed exactly those 18 records to
  744,110 B on first publication and occupied **1,245,184 B** after reclaim, before
  any additional compression. Extra full recode recovered only one 4KiB block,
  by coalescing three packs into one. This is not an established savings on
  publication CPU or all engine traffic.
- Existing archive repack's **25% raw-benefit rule**, applied via the native
  repack function and exact option, reached the same 1,241,088 B without the
  eager change. It rewrote 2 packs, reading 1,575,067 logical B and writing
  745,414 pack B: 33% fewer logical input bytes and 39% fewer output bytes than
  full recode. It leaves 2 packs, with 80 extra file bytes but equal ext4.
- Price-current mixed refused both candidates and stayed at CDC footprint.

Do not add a default publish hook based on this cohort. The existing selective
repack is a real baseline, not zero-threshold reclaim, but still needs an extra
pass. Next separate publish CPU and crash/reopen behavior on larger mixed stores
before making a decision.
