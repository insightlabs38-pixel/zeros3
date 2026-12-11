# LR456: practical sparse/dense access-path crossover

[Kester et al. (SIGMOD '17)](https://khoury.northeastern.edu/home/pandey/courses/cs7270/fall25/papers/queryopt/kester-sigmod17.pdf)
show why choosing scans or probes depends on physical representation
and workload, not a universal percentage. [Müller et al. (SIGMOD '25)](https://www.cs.cit.tum.de/fileadmin/w00cfj/dis/papers/btrees-are-back.pdf)
provide a newer example of lookup and scan costs diverging with key
shape and node layout. [Disco (SIGMOD '25)](https://2025.sigmod.org/toc-3-1.html)
offers a different, persistent approach to avoiding probes across all
LSM runs. ZeroS3 already has its own locator, so MA1248 evaluates only
whether fewer primary-location questions should be asked; no extra
routing table or file format is justified.

[Spotify's 2026 RAP engineering note](https://engineering.atspotify.com/2026/7/indexing-the-data-lake-for-online-point-queries)
shows the practical point-lookup benefit of eliminating dependent
cloud reads, but applies to different Parquet files and service
requirements. The transferable lesson is to measure a whole path,
not to import the index: MA1240's per-mode CPU/heap curves and MA1245's
actual signed verification constrain the sparse branch. MA1253 sweeps
ordinary-ingest manifest density around the conservative guard rather
than inferring a fleet-wide threshold from the two endpoints.
