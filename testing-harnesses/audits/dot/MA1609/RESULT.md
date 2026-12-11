# MA1609: filter expired markers before sorting multipart listings

On DF73/74 ListMultipartUploads, compare early marker filtering
(including zero-limit early finish after checking the bucket),
typed sort, and both. Synthetic legal metadata: 22,000 pending
uploads with repeated keys, two buckets and grouped/ungrouped
prefixes. 140 exact signed XML pages, alongside pointer
identity, compound markers, groups and truncation checks.
Five interleaved pairs.

| Page scenario | Both CPU ratio | Both allocated bytes for ten calls |
|---|---:|---:|
| Full first page | .818 | 7.785 MB -> 7.785 MB |
| Flat late marker | .117 | 7.703 MB -> 0.392 MB |
| Duplicate-key cursor | .157 | 7.620 MB -> 0.738 MB |
| Grouped late marker | .155 | 5.853 MB -> 0.610 MB |
| Prefix-restricted late page | .716 | 0.505 MB -> 0.197 MB |
| Zero-size page | early return | 7.610 MB -> 0 B |

Same membership eligible after the compound cursor, not a change
to delimiter grouping or next markers. Typed sort can help on
the first page where no marker is useful. The grouped late case
still allocates about 8,060 objects over ten calls; examine
prefix construction separately before qualifying a bundle.
