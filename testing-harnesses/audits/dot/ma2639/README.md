# MA2639: real signed check of bounded native envelope reuse

Re-use the exact initial render only when it fits within
256 KiB of retained slice capacity. Compare two duplicate
stock controls and one reuse lane on real curl and CMake
archives, each as four keys with the chunks already present
at the destination. Compare prepared and sent wire bytes,
commit counts, object digests, signed stats, and allocation.
This tests a deliberately promising warm metadata case; it
cannot establish a global replication or cold workload win.

All 42 alternated runs kept exact signed commit bodies and
stats. The real request bodies were 31,139 and 70,299 B.
Median allocations fell only ~49–77 KB for curl and
~44–108 KB for CMake, from ~21 MB and ~59 MB respectively.
Median CMake time was 88.4 ms vs 90.2–91.3 ms; curl was
41.4 ms vs 36.1–36.4 ms. Do not promote retention by
default: the small rendering win did not survive consistently
at the full signed entry point, even in its intended warm
case. The code and exact controls are retained for reuse.
