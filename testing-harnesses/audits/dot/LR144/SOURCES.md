# LR144 primary sources

- Michael Dang’ana, [FractalSortCPU: Bandwidth-Efficient Compressed
  Radix Sort on CPU](https://arxiv.org/html/2605.10390v1), May 2026
  arXiv v1, full HTML. §§III–IV, Algorithms 2–4 and Table I detail sparse
  compressed histogram state and batch updates. Its principal evaluation
  is at narrow precision and large input/parallelism. Do not transplant
  bandwidth claims or compress away the rest of a 256-bit key.
- Zelun Liu, Arif Arman and Dmitri Loguinov,
  [Typhoon](https://irl.cs.tamu.edu/people/zelun/papers/bigdata2025-tr.pdf),
  IEEE BigData 2025, DOI 10.1109/BigData66926.2025.11402641, full author
  report. Its slice-backed LSD buckets and virtual remapping reduce
  working memory at cost of engine/OS complexity. Its evaluation
  separates wide key-value versus key-only cases and measures cache
  behavior. We compare a much smaller first-digit MSD primitive
  with a straightforward scatter control in portable Go.
- Marius Kuhrt, Bernhard Seeger, Sebastian Wild and Goetz Graefe,
  [Adaptive sorting for large keys, strings, and database rows](https://livrepository.liverpool.ac.uk/3193817/),
  BTW 2025. [Full author PDF](https://www.wild-inter.net/publications/kuhrt-seeger-wild-graefe-2025.pdf),
  §§3–5. Their offset-value codes and natural runs separate comparator
  cost from presorted input effects. Our digests usually differ early;
  already sorted or reverse inputs must retain the incumbent fast path.
- Finn Moltmann, Tamio-Vesa Nakajima and Sebastian Wild,
  [Virtual-Memory Powersort](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.ESA.2026.14),
  ESA 2026, DOI 10.4230/LIPIcs.ESA.2026.14, full proceedings HTML.
  §§3–5 and Figs. 4–6 address buffer complexity and run entropy; they
  do not imply that a VM stable merge pays on an unstable exact
  bundle digest plan. Their sensitivity to existing order motivates
  presorted and partially sorted controls.

Search families: cache-efficient in-place radix, large keys/rows,
and current adaptive sorting. No downloaded implementation was used.
