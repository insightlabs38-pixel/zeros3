# Unit 908 / independent native patch #194: ACCEPTED focused MA55 posting query scratch
Exact DF167 owner, candidate engine Git 5f5e6ef36ebc9273cb62b48376118837c0b609a5 SHA256 155718e3fb064016a8a21bdf4a52893ddd175c6ef7e5247ac51c589694214646. Retains original lazy allocation at fewer than eight verified runs; private scratch at eight or more. No shared decoded state, no persistent change, no read/proof/ordering/retire semantics changed.

Actual native 2,048 sources, 1,536 live, 512 retired, 32,768 postings, 9,438 distinct features, real re-grouped 1/8/32/64-run directories; 192 timed native arms, each 256 queries. Exact ordered posting results and complete ReadAt trace hash in every initial pair, same calls/bytes in all arms, original whole object readback and deep verification. Eight simultaneous readers at each run width. Allocation (MB) for hot/uniform/mixed:
- 1 run: .492/.406/.304 unchanged.
- 8 runs: 3.346→.626, 3.175→.468, 2.390→.465; mixed CPU somewhat worse despite large allocation gain.
- 32 runs: 12.887→.632, 12.549→.468, 9.486→.465; paired median CPU ratios .516–.911, 22/24 wins.
- 64 runs: 25.657→.637, 25.132→.468, 18.976→.465; paired median CPU ratios .462–.641, 24/24 wins.
Focused normal PASS, race PASS on 1/64 native runs with actual eight simultaneous readers, producer identity PASS, replay equality with zero fuzz PASS. Not a full owner gate or cumulative integration claim. 194 accepted, 81 published, 113 separately preserved (pending publication authorization).
