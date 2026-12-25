# DF193 state

- Status: ACTIVE (claimed). Contributor slot 2 of group DF192/DF193/DF194/DF195. DF195 integrates, qualifies and publishes.
- Owner token: df193-a55ef1b63d44. Claimed 2026-12-25T17:21:14Z; lease expires 2026-12-25T22:18:05Z.
- Baseline pin: research/next 63e85fbd472762db6e36385b430047ce032161ed (DF188_COMPLETE DF189_COMPLETE DF190_COMPLETE DF191_COMPLETE
  DF188_DF189_DF190_DF191_INTEGRATED, all leases released), engine blob 6979dffec88f1e4946e7871ea151e20dbf449f52.
- Predecessor slot DF189: READY 2a92a7ce, released, merged in the pin. No recovery needed.
- Scope: **code records**, a pack record codec for machine code (x86-64 by instruction fields, AArch64 by byte lanes with absolute targets), any container, no format parser.
  Why: in settled native stores 65-93% of pack bytes are static (codec 10) records of machine code, which has no coder of its own (text: DF135/173, numbers: DF139, tables: F54/DF173;
  DF109 normalizes Go containers only, opt-in). Screens on fetched binaries: -19 to -23% of x86-64 code records, -9% of AArch64, over the best coding of the pin.
  Not chosen: a reference shared by packs (settled text stores hold 3-5 packs, DF132 saw at most 8), Huffman tables shared by a pack (1-4% of small records, DF135 idea 2).
- Baseline for A/B: the pin. Invariant: a record decodes to its bytes whatever the instruction parser makes of them; proof stays SHA-256 of the record; older builds refuse by feature.
- **Reserved: pack codec 17, store feature `packcode`, section 4b7** (codec 16 and `packref3` are DF194's; reference pages are left to it). Touches encodeAlone, pack codec lists, feature lists.
- Remaining: engine, tests, held-out set, store and read A/B, report, READY.
