# LR140 primary references
- [Ni et al., Arctic, OSDI 2026](https://www.usenix.org/system/files/osdi26-ni.pdf),
  17 pp., SHA-256 d7c7a34fe4236c12cff9ae09d8dc4ba1700b7e5180ab7991ab653242285304bc.
  Prefix/range traversal in a new index is an alternative, but its stated
  non-linearizable scans are not equivalent to ZeroS3's pinned namespace view.
- [Schimmelpfennig et al., DPA-Store, OSDI 2026](https://www.usenix.org/system/files/osdi26-schimmelpfennig.pdf),
  19 pp., SHA-256 100bc832d6413b4dfcf4490cffb210b189f6293313511204498acbd9192c42cd.
  Separates ordered traversal and fetching host-side values. Our measured
  scope stops at selection and does not try to reproduce NIC throughput.
- [Tiered-Indexing, VLDB Journal 2025](https://d-nb.info/1376958236/34),
  24 pp., SHA-256 9d2484bfa735b6be6d88a964962b8c9a9d6be152d12db3280a04bd34daedab9a.
  Evaluates skew versus actual range layouts; use both uniform lengths
  and mixed spans rather than inferring overall performance from deep groups.
- [Matsunobu et al., MyRocks, PVLDB](https://www.vldb.org/pvldb/vol13/p3217-matsunobu.pdf),
  14 pp., SHA-256 8341789117fb3b775ca4855b029980ee7c430c6d0653a9638ce2cb146e254d34.
  §4 discusses distinguishing short seeks from advancing, and range work
  across sorted runs. ZeroS3 doesn't have the same bloom-filter opportunity.
- [Amazon S3 ListObjectsV2](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListObjectsV2.html)
  is the primary external API reference. This trial checks the existing
  internal page contract; it does not validate every general/directory
  bucket S3 policy or signed HTTP rendering.
