# Held-out run, fixed before its data was fetched

Development used the Python 3.11-3.13 standard libraries of the host. Held out: Django 4.2.16, 5.0.9 and 5.1.1 (source releases, a text history)
and SciPy 1.13.1, 1.14.1 and 1.15.0 (wheels unpacked: shared libraries), each prepared as the shapes small, large and mixed by the pin's engine
(TestDF167LabPrepare). Engine and constants (4 objects at once) stay as they are at this commit. Links: 20 ms / 1000 Mbit/s and 50 ms / 200 Mbit/s,
shaped on one host. Three rounds, arms alternating (new, pin, and the pin again as A/A), medians.

Expected, new against pin:
1. offload of a shape with at least five objects: at most 0.6 of the time, the same bytes up;
2. offload after a recall: no object bytes up, at most 0.45 of the time;
3. offload after a cut link: fewer bytes up wherever the cut run had finished a part or an object that it did not publish, never more;
4. recall: time no worse than A/A; where packs are coded, at most 0.6 of the CPU;
5. recall after a cut link: fewer bytes down;
6. CPU of any step at most 1.1 of the pin's.
