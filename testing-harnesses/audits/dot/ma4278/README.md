# MA4278: confine a verified 256 KiB suffix to the live top-level range

One clean producer stamp from DF110/111. A body may keep a detached
verified suffix only between adjacent output pulls of an active
top-level range. Do not create a copy beyond the actual request end;
clear it on early close. Whole reads, background readers, and nested
body inputs keep stock. Verification, signed bytes and persisted
records do not change.

For each frozen family, 64 lifecycle checks covered served ranges,
background ranges, exact final output, and early close; all 32 eligible
foreground first pulls admitted a suffix. A separate actual numeric
body opened at depth two held no suffix. Both ordinary/race passed.
Three rotated signed comparisons: CPU median down in all 12 cells
at 512 KiB (9.9–31.6%, median 20.4%; 33/36 paired wins). Allocated bytes
fell 15.5–18.8%. Wall medians varied from −31.5% to +4.5%. At 32
held first writes under the warm-cache case, the extra live heap is
still about 4.07 MB, about half of the first full-window idea. Proxy
request geometry differs across real tensor schemas; see LR1036.

Short and whole lanes showed mixed elapsed variation and nearly flat
allocation; the successful 512 KiB behavior is not a broader service
latency promise. Both Linux builds and exact patch inverse qualify this
narrow candidate. No audit default or upstream change.
