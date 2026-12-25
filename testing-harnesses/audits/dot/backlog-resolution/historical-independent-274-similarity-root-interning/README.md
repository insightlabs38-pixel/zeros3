# Independent native patch #274: bounded exact similarity root interning
Exact DF187 owner. Sample overlapping same-scope immutable snapshots to select path; an exact digest and UUID lookup retains first matching root, never merges distinct UUID on a digest collision, caps new map entries to twice original namespace count (minimum 256) and retains original fallback. Native verified manifests and full build/refresh remain unchanged.
Actual 16 overlapping snapshots: original census 70,656 roots vs 5,120 distinct retained, allocation 27.16→0.837 MB, retained 5.88→0.393 MB; final median 57.62→11.54 ms. Full native staging allocation 94.95→20.80 MB, one final sample 982→125 ms (not a stable end-to-end speed ratio). Exact native catalog/run SHA; 0/4-snapshot controls, dense unrelated overlap fallback, forced digest collision and cap, actual native incremental refresh and tombstone/prune, deep source. Targeted normal, race, producer identity and no-fuzz exact source replay passed; not a full gate.


Exact original historical artifact sha256: 42151e624f53e7c3a441f65339984b060b2f7fb085bf7c5d8b0e0d9c9686263b. Independent study or checkpoint; not a cumulative patch.
