# MA1717 | Reuse the probe median for cross-cluster accounting?

Stock DF77/78 synthetic B5 native family. Count cross-cluster base references using the coordinate median already available while probing rather than sorting the same coordinates a second time. This keeps repetitions and the denominator exact; all 14 paired full probes reported one cross-cluster request out of 66, with identical layouts and byte-exact replay.

Do not select this as a standalone change. Median allocation calls fell 12,901 to 12,772 but bytes were flat (10.51 to 10.55 MB), and whole-family elapsed time did not improve (10.62 to 11.22 ms in this run). Read and decode costs dominate. Preserve the prototype as a control if the probe reader becomes materially cheaper.
