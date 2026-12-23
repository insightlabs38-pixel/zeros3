# F47-I6: source pack as one logical protected domain
**Disposition:** strong architecture reference with explicit redundancy lower bound, not a native domain/ownership policy. Exact owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a.

Existing local parity mode assumes original data columns remain readable, while native independent-domain mode copies every data/parity column externally. To tolerate loss of the entire source plus up to m−1 other domains, at least k+m−1 independently placed external fragments are necessary in an ordinary equal-symbol k-required single-column-per-domain model: after m−1 external failures, at least k must remain. Counting the source's full pack as one logical data column, not k independent domains, meets that bound. The ordinary m/k extra local parity arrangement cannot supply k surviving fragments after full source loss when m<k; it is a different contract. More general unequal-sized codes require independent analysis of information content and domain placement.

Actual two 8 MiB raw-rooted native packs from previous authentic CLDR/CRD and gzip inputs, existing native encoder/slice hashes. Build all columns using ordinary encoder into owned local files, same reference metadata descriptor per file. Record external allocation of all columns, then remove external column0 and simulate unavailable original source. Decode using only surviving external files whose every slice matches native hash vector, with trusted descriptor SHA retained as test context. Exact recovered slice hashes and entire pack SHA, one fully written rebuilt pack verified by native pack validation per geometry/family.

| geometry | full external allocation bytes | hybrid outside-source bytes | parity only bytes | relative reduction |
|---|---:|---:|---:|---:|
| 4+2 | 12652544 | 10543104 | 4218880 | 16.67% |
| 8+2 | 10588160 | 9527296 | 2121728 | 10.02% |
| 4+3 | 14761984 | 12652544 | 6328320 | 14.29% |

Both packs same logical length 8397392 B and same allocation geometry. Counts include reference full descriptor replicated with each column, not native ZSPS file metadata; equivalent encoding and descriptor price in both compared arms. Source pack allocation itself is not included in either external quantity. Each family exercises every source-absent plus zero through m−1 other external omissions: 6 (4+2), 10 (8+2), 22 (4+3), all 76 combined exact. A native rebuilt pack passes full verification in all six geometry/family combinations. Same-device test files; not actual independent physical domain availability.

Native composition must explicitly model source-domain identity, source removal/recovery without access to local configuration, atomic set generation publication, independently durable descriptor trust, repair of local column/source and replacement of external domains, and ensure a local placement never counts as several independent physical failure causes. No new native mode or policy proposed by the test alone. Keep as an alternative between all-external coding and local parity; real independent topology required.

Reproduce exact owner with test; Go1.27 GOMAXPROCS=2; ZEROS3_BACKLOG_230_ROOT points to earlier ingress/volume fixtures. `go test zeros3.go zeros3_backlog_prot230_test.go -run '^TestBacklogProt230SourceDomain$' -v`. Build/panel passed.
