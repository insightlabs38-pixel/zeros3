# MA2617: local sync plan needs only one digest membership table

Point replica plans already dropped the local offset table. Local
file uploads still need first offsets, but the same map can test
membership (including valid offset zero). Compare duplicate stock,
one table with the stock hint, and one table with a smaller hint
when duplicates are frequent. Use real decompressed release
chunk lists plus high-distinct, duplicate-dense, and small
controls; require byte-identical logical plan, first offsets
and declared lengths. Stage no default change if end-to-end does
not justify it.

All 140 arms matched exact native plans, including first offsets
and declared lengths. With one table and the stock hint, CMake
all-distinct fell 84.7→58.1 KiB and curl 28.2→21.8 KiB;
8,192 distinct fell 1,551→1,125 KiB. The small hint saved more
on duplicate-heavy input but made CMake's all-distinct arm
2.5–2.8× slower and allocated more than the normal hint.
Qualify only removal of the redundant table, not the smaller hint.
