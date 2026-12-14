# MA2935 · Reuse the sorted authority roster in reachability

The already qualified MA2929 listing is sorted and unique. Every
reachability pass currently rebuilds a hash map from that slice,
then expands and sorts its keys again to report live and orphan
authority records. Hold the list directly and compare exact binary
search against a 257-entry prefix fence for large rosters. Preserve
the initial listing snapshot, retirement and lookup semantics, output
order and all faults. Compare beyond the same clean MA2929 base.

Test on real dense and mixed ext4 object namespaces with real history
prunes yielding orphan bodies, plus non-authority controls. Count and
verify every roster decision, reachability result, exact signed bytes,
and allocated bytes for the complete reachability scan. Do not treat
the sorting reduction as a full-Repack result.
