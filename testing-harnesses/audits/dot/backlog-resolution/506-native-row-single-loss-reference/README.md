# 506: actual native verified row read and last-inverse reference

Unit506 actual local synced native encoded columns, native ordinary verified row reader with selected single-loss inputs, four families k4/8/16 m2 slice4/64KiB, exact helper source read counts, actual SHA and whole native pack verification. Stable last-inverse cache median1.163x (21/24 case wins), alternating1.093x (16/24); overall alloc1.003x stable and ~same alternating. Stable 64KiB k4/8/16 median1.145/1.339/1.169x all12 cases win; stable4KiB variable but median1.12/1.161/1.178x. Reduced solver stable1.130x (19/24), alternating1.041x (14/24), noisy outliers. Narrow reader-local exact last-pattern reuse strong enough for independent native candidate 507, no combining with reduced or table. Reference only, 129 qualified/81 published.

Exact owner DF151 41fabe8c60e7769a411d3dde0321347790e42840. No actual live store altered.
