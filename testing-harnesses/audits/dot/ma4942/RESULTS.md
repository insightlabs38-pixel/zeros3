# MA4942: the no-op checkpoint validator vetoes the nil-callback port

The original and generalized root readers accepted the same freshly encoded UTC payloads and returned the exact same last UUID cursor normally and under race. All arms allocated zero. However, the no-op validator at 24 entries increased median ordinary wall time from 0.807 to 0.948 ms and race from 13.992 to 18.632 ms with no paired wins. At 2,048 entries, ordinary wall was 3.939→4.414 ms; race was mixed. These are isolated repeated validator calls, not whole-store startup timing.

Do not select the optional/no-op dispatch shape from MA4936/MA4938, even though its whole-store totals win was real. The independent empty-callback control caught work that the checksum callback obscured. MA4944 passes the already-validated size as a direct extra callback argument instead, leaving the no-op and real authority callbacks in the same unconditional loop. MA4934 remains the checked stats patch.
