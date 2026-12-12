# MA2131: refresh only the new bytes of grouped authority

One native writer publishes exact generations while a separate
shared Store indexes them. Compare stock, scan only the previously
unindexed suffix with absolute offsets, use a sized read for
files/suffixes up to 1 MiB, and both. This does not memoize auth
results or skip any frame check. Exact live generations, records,
signed reads and the group/authority closure are preserved.

| Initial live group | Stock allocated per refresh | Suffix | Sized read | Both |
|---:|---:|---:|---:|---:|
| 9,224 B | 204,717 B | 3,896 B | 104,187 B | 2,120 B |
| 483,729 B | 1,360,843 B | 3,896 B | 579,376 B | 2,120 B |

Seven rotated panels, five real externally observed appends per arm.
The larger lane's direct refresh median CPU was about 988→8 µs with
both. This is not end-to-end signed response latency. MA2132 covers
actual group rollover and MA2134 profiles the signed path during
appends versus the no-append control.
