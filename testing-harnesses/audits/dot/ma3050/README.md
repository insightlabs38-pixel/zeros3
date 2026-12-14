# MA3050 · Exact logical reset held on noisy controls

The logical reset preserved all 163,840 exact ring queries, 12 native
match cases, windowed locality and diagonal-reset controls. It clears
only the count rather than the entire array and scans only live slots.

On the unrelated loc=0 probe, candidate CPU was 0.50× versus the
midpoint of stock pairs, but the two stock samples differed 3.42×
at the median. Against the faster stock sample the same candidate
was 0.99×, and faster in only four of seven pairs. No demonstrated
default throughput gain. Keep the stock ring. Revisit with a pinned
whole-optimizer profile if cache reset remains a material cost.
