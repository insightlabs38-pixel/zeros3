# MA2101: qualify authority cut bookkeeping on real writes

Native `authWritePieces` on a cold store and on a store already holding
exact chunks. Compare direct cut traversal, exact piece-list capacity
when more than one piece, and both. Each of 120 arms checks the exact
ordered digest and length roster, closes, reopens and confirms every
persistent CAS piece matches. Source bytes are derived from the pinned
curl archive; the wide program is constructed from 256 valid frames.

The wide 129-piece warm arms allocated 6.0% less for streaming and 9.8%
less for both; wall time was 8.4% higher for streaming and 1.0% higher
for both, each faster in only one of five pairs. The cold combined
wide case allocated 1.6% less and had mixed timing. Small warm raw
lists gained 8.2% allocation from reservation; warm single-frame
streaming gained 1.4%. Do not generalize MA2099's isolated kernel
speedup to publication or advance this combined patch on these results.
`summary.tsv` contains all stock-normalized paired medians.
