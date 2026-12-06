# MA153: faster isolated keys did not justify changing the planner

The planner looks up a binary digest in a map keyed by already available
hex strings. Five exact layouts compared build, retained space and reads.
At 65,536 keys, median random hits fell from 92.7 to 26.6 ns with direct
binary keys, but its model build rose 11.8→20.1 ms with one observation
per key, and retained metadata rose 3.49→5.25 MB while the existing
string refs stayed live. Flat slots retained 3.15 MB alone, but needed
22.7 ms to build and a larger transient allocation than the original.

Native plans actually used 1.11–1.26 lookups per target with one physical
pack and 3.33 across three physical copies. Building the filter plus the
real summary/plan still did not reliably win. Direct slots were 0.97×
on the duplicate fixture but allocated extra memory. No new map promoted.

A four-byte table isolated encoder ran 13.9 vs 50.8 ns; its no-map
query control also improved. Against **identical frozen stores**, the
exact source patch gave paired whole-plan ratios of 0.946× (513 keys),
1.047× (4,096 actual root keys) and 1.018× (three copies/513 keys).
All report hashes matched. The larger result did not replicate the
microbenchmark win, so keep the code as an independent experiment only.
The preferred audit source remains MA152. No storage bytes changed.
