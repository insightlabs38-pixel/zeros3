# MA832: strong OFS leaf-reuse result after MA829; REF scope mostly unaffected
On the exact stamped inflater base [MA829](../MA829/RESULT.md), repeated the full Resolve stage with exact object IDs, records, payload samples and stats on eight packs. Only structurally terminal nodes with **no OFS children** and **no unresolved REF waiters** can borrow output memory; every payload keeps its standard Git object hash and consistency checks.

- Git OFS: **0.643× CPU / 0.187× allocated bytes**, 915 of 960 deltas eligible.
- Libarchive OFS: **0.620× CPU / 0.218× allocated bytes**, 872 of 962 eligible.
- Both OFS families improved in all 14 matched pairs. The REF packs exercised only 13 and 11 eligible leaves; allocated bytes 0.957×/0.987×, and CPU mixed, including a slower Libarchive REF median. No general REF improvement claim.
- Reusing decoded program buffers independently cut ~12–13% of allocation **events** but under 1% of allocated bytes on the four tested real workflows, with mixed CPU. Do not carry that factor. The measured output scratch itself is request-local and sized by the strict leaf target guard.

[MA833](../MA833/PLAN.md) qualifies only bounded leaf scratch after MA829, preserves the underlying helper's empty semantics, and checks reconstructed ID sets across OFS/REF equivalents. [Raw](raw/matrix.log), [ratios](raw/ratios.txt), and [corpus receipts](../MA820/raw/fixtures.log). No default or new format without scoped clean proof.
