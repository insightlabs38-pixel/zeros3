# MA4348: reject broad directory-reader swap

Real directory names and type bits match stock exactly, including
a subdirectory, dangling symlink and FIFO. 60 measurements in
both ordinary and race. At 32,768 files, post-GC returned entry
heap falls 3.744 → 1.917 MB (−49%). But total allocation rises
5.80 → 8.10–8.91 MB, and median warm process CPU rises
9.05 → 11.17–12.54 ms. At 4,096 files the direction is the same:
0.475 → 0.246 MB retained but every variant slower in all five
pairs. At 128 files memory falls but there is no reliable
speedup and allocations still rise.

This is directory enumeration, not whole directory recursion or
sync throughput. No default. Keep the portable prefix-only
MA4356 distinct; removing path processing has a different cost
than preserving narrower entry objects through recursive work.
