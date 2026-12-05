# ZeroS3 Dot research state

- MA55 closed EFFECTIVE, 2026-12-05T10:39:14Z. Selected tombstone read at 1,048,576 IDs 31.09 to 4.21 MB allocated and 11.04 to 4.30 ms in isolated pairs. Private query scratch reduced absent-window allocation 197,376 to 1,792 B/op and time 137.9 to 86.6 us across verified 128-run files. Batched catalog checks and exact sorted union remain verified; rejected monotone cursor retained separately.
- Reviewed closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 lines 88049–88659, plus adjacent lookup helpers. Latest upstream observed fa57fbe5ea07013ee4e0b216cb113196bd9cc0ed. Independent experiments and tested patch composition are only on audit/dot.
- Next MA56: offline authority memory controls and command-entry work, starting at authSoftLimit or its equivalent on the latest closed pin. See MA55/NEXT.md. No lease claimed.
