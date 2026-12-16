# MA4202: suffix alignment wins at its aligned width, not everywhere

Two pinned real DuckDB files with approximately 61 KiB genuine footers.
Compare stock, inline 8-byte trailer only, and genuinely external 8/16 KiB
footer-body pieces aligned from the start or end. Exact native and signed
range results, plus signed whole. Report actual representation-source
bytes from the cold independent reader; separately signed requests are
checked to choose the same native representation. No device/time proxy.

| Cold 16 KiB suffix | Stock | Start-16 | End-16 |
|---|---:|---:|---:|
| 384 columns | 162,532 B | 129,908 B | 117,822 B |
| 768 columns | 156,415 B | 123,793 B | 111,578 B |

End-16 needs one external body component versus two for Start-16 at 16 KiB,
and drops 12.1–12.2 KB per read. At 4 KiB End-16 instead costs 4.2–4.3 KB
more than Start-16 because the short terminal fragment becomes a full
16 KiB piece. End-8 improves 4 KiB vs End-16, but 32 KiB uses twice the
footer components. Both layouts preserve independently validated body
bytes. Allocated ext4 was unchanged across the controls. Whole-footers
slightly increased source bytes and component count after splitting;
64 KiB was essentially flat or a little worse, not evidence against
potential gains on actual footers larger than 64 KiB. Aim for an observed
client mix, not a single suffix width. [MA4204](../ma4204/PLAN.md) tests
wider actual footers; [LR1012](../lr1012/PLAN.md) traces DuckDB queries.
