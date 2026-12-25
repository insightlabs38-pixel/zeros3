# DF180 held-out plan (written before any of this data was fetched; the engine is the commit that adds this file, or a later one whose change is named in the README)

Development: Django 4.2/5.0/5.1, requests, Flask (`lab.py dev`). It changed two things: how full a store may be is now counted in parts of its capacity
(relative to the average it kept content away from nearly empty stores), and verification no longer reads again what an earlier root proved.

Held out, `lab.py held`: sdists of SymPy, SQLAlchemy, NetworkX, Matplotlib and Twisted, 12 maintenance branches as 12 buckets, a snapshot per release; NetworkX also as
a file tree with generations, Twisted as ext4 images in volumes. Two rounds, order of arms rotated. The placement lab on the same source store: exact chunk sets,
the engine's own rule, means over 20 namings of the stores, 4 and 8 stores.

Promise compared: any one store or device may be lost. Arms: a copy of the directory with `verify -deep`; `protect` with 1+1 and 2+1 domains; a pool of 2; a pool of 4 with two copies; the same by hash alone.

Expected:
1. Every root comes back equal from a fresh store after the source and one member are deleted, in every run.
2. Placement lab, stores nearly empty: content stores at most 2.10 times the unique bytes, the hash by lineage at least 1.10 times as much as content, a hash by root at least 1.4 times.
3. Placement lab at 60% of the capacity: content leaves no more copies without room than the hash by lineage, and the fullest store has at most 1.4 times the average.
4. Chunks spread by hash: losing any two of four stores hurts at least 95% of the roots; lineages: at most 25% on average.
5. Processes: a pool of 4 sends at most 0.92 of what the hash sends; a pool of 2 takes at most 1.05 of two directory copies.
6. Putting everything again takes at most 0.15 of the time of the first put and sends nothing.
7. Slower than the offline ways: putting takes 5 to 20 times as long as `cp` with `verify -deep`.
