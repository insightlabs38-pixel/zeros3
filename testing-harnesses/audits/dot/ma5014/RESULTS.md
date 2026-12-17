# MA5014: signed CLI pilot avoids staging a proven byte-identical singleton

From a single pristine DF123/124 stamp, an existing verify-and-keep proof
is enabled only for a fully-live merge-only singleton with compatible
pack format and ordinary same-tier compression. It compares actual
encoded bytes and verifies the original pack; proof failure follows
normal carry. Does not change any storage floor or source/stage cap.

Real signed CLI, twelve already compressed packs, three manual epochs:
- Count-one with default staging: 20,898 stock reported writer bytes
  across three epochs → zero in candidate; stable IDs, 12 packs and
  98,304 ext4 allocated bytes both. Existing retention stays exact.
- Count-eight control still merged 12→5, 98,304→90,112 allocated bytes.
- Count-one with an explicit 1 MiB stage cap stays on the stock path:
  the same 6,978/6,947/6,973 reported bytes, nothing physically retired.
- Every signed body matched after reopening; deep verify passed.

Exact Linux amd64 CLI build and forward/inverse patch preserved.
Writer counters and pack staging, not CPU or device throughput. The
first test attempt correctly refused PUT at the real ext4 floor; room
was recovered before rerunning CLI using the already verified build.
Full race / both-build / crash and refusal holdout remains MA5016.
