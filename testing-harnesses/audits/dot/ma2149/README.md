# MA2149: Use the verified sealed-entry count for sizing

Bound eager capacity using the minimum encoded entry width and the normal group target; the parsing loop and all original read/CRC checks remain. The harness uses a real 469-entry sealed curl group and an unsealed 235-entry control, seven rotating pairs of 25 stored group loads. Each entry, location, end, seal state and reopened source object matches exactly.

Sealed allocation fell from about 84.4 KB to 51.7 KB per warm group load; median paired allocation 0.613×, CPU 0.561× and wall 0.530×. Wall wins six of seven, CPU five of seven. Unsealed allocation is unchanged and timings are mixed. This component does not replace the normal group loader or modify the on-disk index.
