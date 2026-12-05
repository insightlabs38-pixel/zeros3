# ZeroS3 Dot research state

- Status: LR28 evidence qualified on closed DF38; next MA40 returns to the first unreviewed systematic region after MA39.
- Tested baseline: DF38 7a97e801e273c9a56317590a25b14cfd5549bb70. Last observed read-only research tip 2fad4a4de0f61ac693a1bb7549f29eaed7e271b6 was not a DF39 closure, so it was not used.
- LR28: stock allocation hotspot verified; reader/prefix pair saves 25.6% median fixed CPU without moving the wire or omitting checks. Typed FSE sorting independently reduces allocation. Same-window model buffer reuse saves allocation traffic but retains 16 MiB in the raw-tail control, so it is not a general default recommendation.
- Previous: MA39 4399fff977653f58a57a5e16412a4915d5fb16f9 and CPU follow-up 28b9ec4c5cac3dd13001b10b429a87de5b762739. No production files or other branches changed.
- Next: MA40 exact Zstd section after repZShistory.exec, especially FSE inverse and bounded proof buffers. See LR28/NEXT_UNIT.md.
