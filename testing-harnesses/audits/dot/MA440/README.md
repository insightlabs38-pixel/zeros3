# MA440: borrow the verified SST member directory

The SST structured adapter already has an ordered member directory. For its canonical recipe split, parse the head and look up member IDs directly, rather than building a concatenated wire buffer and then copying its digest suffix a second time. The existing total-length and role checks, decoder range work and component integrity remain in force. When the split is noncanonical, fall back to the existing parser; the test moves a digest into the legacy recipe and verifies that layout still works.

The native tests cover real SST recipes plus a 32,769-member parser-shaped control. All 800 old/new range reads and the raw wire round trip matched. On that diagnostic, per-read allocation fell 6.34 to 3.93 MB, not measured disk usage. Select after MA438. Use this test with the MA437 geometry fixture and public lab files. Combined native, race and standalone receipts are in MA441.
