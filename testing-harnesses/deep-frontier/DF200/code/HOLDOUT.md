# DF200 hold-out, fixed before its data was fetched
Engine: the checkpoint after 1a (zeros3.go as committed with this file); control: the pin 6bd62120. Lab: zeros3_df200lab_test.go.txt; data: fetch.py. Development used Django
(8 releases) and SciPy (4) only.
Data: sympy 1.9 1.10 1.10.1 1.11 1.11.1 1.12 1.13.0 1.13.3; botocore 1.31.0 1.32.0 1.33.0 1.34.0 1.34.100 1.35.0 1.36.0 1.37.0; pandas 2.1.1 2.1.4 2.2.0 2.2.3.
Each release is the next generation of one tree (its files) and of one volume (an ext4 image of them), two days of maintenance passes between.

A. Reads. The pin builds each store with every generation in the cold tier; both engines read copies of it. 20 ms at 1 Gbit/s and 80 ms at 100 Mbit/s, memory page cache of
64 MiB, empty before each step, no disk cache. Two rounds, arms in turn, the pin twice (A/A), nothing else running. Every byte compared.
B. Placement. Both engines run the same life with default rules. Counted, not timed.
C. No benefit: reads of B's pin stores, which are local.
Expected, new against the pin:
1. tar and export of a tree generation: GETs at most 0.25; time at 20 ms at most 0.4 (tar) and 0.5 (export), at 80 ms at most 0.5.
2. export and digest of a volume generation: GETs at most 0.5, time no worse than A/A.
3. First mark after a start and `verify`: time at most 0.5.
4. Bytes fetched by whole reads at most 1.1. Twenty random files or blocks: within A/A.
5. B: local bytes at the end at most 0.75; the newest generations read with at most 2 GETs; device writes of maintenance at most 1.3; its CPU at most 1.4.
6. C: within 5%, or within A/A.

Changed after this was written and before any held-out result was looked at: map nodes stay near and only the content of old generations moves away (a mark, `verify` and
listings must not need the remote); a jump in a map shrinks the plan window. Runs of the new engine that had begun were stopped and discarded.
