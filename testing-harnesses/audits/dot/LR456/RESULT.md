# LR456: a conservative gate is safer than a universal selectivity threshold

[Access-path selection (SIGMOD '17)](https://khoury.northeastern.edu/home/pandey/courses/cs7270/fall25/papers/queryopt/kester-sigmod17.pdf)
and [B-trees Are Back (SIGMOD '25)](https://www.cs.cit.tum.de/fileadmin/w00cfj/dis/papers/btrees-are-back.pdf)
support measuring lookup and scan costs separately. Their thresholds cannot
be transferred. [Disco (SIGMOD '25)](https://2025.sigmod.org/toc-3-1.html)
and [Spotify's 2026 RAP implementation](https://engineering.atspotify.com/2026/7/indexing-the-data-lake-for-online-point-queries)
show why avoiding broad reads can help, but both use additional structures.
We did not add one: ZeroS3's existing locator can already find the same primary.

[MA1253](../MA1253/RESULT.md) found spare opportunity above the sparse
guard on one real growing fixture. [MA1240](../MA1240/RESULT.md) found a
counterexample at larger dense scale, and [MA1248](../MA1248/RESULT.md)
already preserves the safe full walk. Keep the gate until comparable
holds exist across locator run shapes, not just across object counts.
