# DF266 state

- Status: ACTIVE. Contributor slot 3 of DF264-DF267; DF267 integrates, qualifies and publishes. Not the final qualifier.
- Owner token: df266-20b4c3936143. Lease claimed 2027-01-02T04:29:32Z, expires 2027-01-02T08:29:32Z.
- Baseline pin: research/next df9687830115e23c66b70d36935ec02c67afbb3a (DF260_COMPLETE DF261_COMPLETE DF262_COMPLETE DF263_COMPLETE DF260_DF261_DF262_DF263_INTEGRATED, all leases released),
  engine blob 0aea3e26d79dfd120d5dcc56eddc52635883f081. Gates there (DF263 raw/gate.txt): fast first FAIL (a shallow clone, four tests of old builds), then PASS; authority PASS 1094 s, on fe85335d.
- Predecessor slot DF262: DF262_READY 95a668da, released, integrated in the pin. No recovery needed.

## Selected scope (section 16zz28, `zeros3 graph temporal`; 16zz26, 16zz27, 16zz29 are left to DF264, DF265, DF267)
Valid time is two properties of DF260's vertices and edges, [from, to) in UTC microseconds or integers, null or missing: no bound. Generations stay what they are: what was known, when.
1. Events of elements with revisions: any order, repeats, corrections, retractions; the greatest revision counts. Policies for edges outside of their ends' time and for overlapping parallel edges.
2. Index of intervals (relational interval tree: two rows a piece) as a derived collection bound to contents: edges at an instant, in a window, and what begins or ends between two instants.
3. Results kept for (generation, instant): degrees, triangles, components of the simple graph, with the multiplicities they need; brought on by signed differences over generations and over time, or made anew; equal contents by either way.
Baseline: full scan and full recomputation. Invariant: an incremental result has the digest of one made anew. Independent: code/oracle.py (NetworkX, replay of events).

## Progress
- Section 16zz28 is in zeros3.go (before "17. Lifecycle"), tests in zeros3_df266_test.go, lab in zeros3_df266_lab_test.go (tag df266lab). First build works: model tests, and three traces against code/oracle.py (24 of 24 equal).
- Next: profile (large differences cost more than making anew), planted defects, both modes, race, fuzz, final lab, report, DF266_READY. Source map, producer sums and test costs are DF267's.
