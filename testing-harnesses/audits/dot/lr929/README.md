# LR929: group before ordering without changing the marker
Recent [Mantle (SOSP 2025)](https://madsys.cs.tsinghua.edu.cn/publication/mantle-efficient-hierarchical-metadata-management-for-cloud-object-storage-services/SOSP25-Li.pdf)
uses a hierarchical namespace for cloud object storage.
[FalconFS (NSDI 2026)](https://www.usenix.org/system/files/nsdi26-xu.pdf)
separates the replicated directory structure from sharded files;
that is not itself an ordered-page optimization. Earlier
[ordered top-K range reporting](https://cs.au.dk/~gerth/papers/soda11.pdf)
makes the cost of requiring output order explicit. These suggest
separating order work from candidate discovery, not importing
distributed indexes or a new namespace format.

On an existing compound-cursor-filtered snapshot, each grouped
prefix occupies a contiguous key interval. Emit its greatest
actual (key, upload ID) tuple so the incumbent walk advances
over all members even when the page is already full. A group
that is hidden by keyMarker still needs the same advancement.
No persisted summary, format or write cost is required.

The executed model checks 4,838,400 deterministic ASCII cases
(prefixes, multi-character and overlapping delimiters, marker
ties, response caps and shuffled maps). All agreed; taking the
earliest representative instead failed 70,329 cases. This is
a finite model, not Go verification or a latency claim.

Prior ZeroS3 MA2437/MA2439 already explored the latest-tuple
representative and bounded selection. This model adds a
reproducible current-campaign equivalence/negative-control
matrix rather than claiming a new algorithm.
