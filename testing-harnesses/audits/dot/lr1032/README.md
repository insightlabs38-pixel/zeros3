# LR1032: ordinary compatibility fixtures do not exercise the wide-footer regime

Pinned [Apache Parquet compatibility corpus](https://github.com/apache/parquet-testing/tree/dd09f3582a7aa86ad6cc6d8445972c845b7b9698/data)
at commit dd09f3582a7aa86ad6cc6d8445972c845b7b9698. There are 87
listed .parquet blobs in its data tree; only eight are larger than
64 KiB. Fetched and verified all eight against their exact Git-blob
IDs. All have PAR1 trailers, and their entire verified footers
are only 230–7,500 B. The other 79 are too small to contain a
footer larger than 64 KiB regardless of their contents.
No file in this corpus activates the proposed wide-footer geometry.

Independently, exhaustive 65,536-residue checking confirms the
joint-vs-thin frame-count condition: 49,152 residues preserve
the count and 16,384 add one. These are equally weighted residues,
not a distribution measured from Parquet workloads. Compatibility
fixtures are useful negative coverage and not population evidence.
The deliberately wide native dual-client results are separate.
