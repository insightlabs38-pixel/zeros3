# DF141/F47: end-to-end frozen capture protection
**Disposition:** strong retained architectural reference, not an implementation patch. Owner DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a. Extends unit 216 metadata-only prototype to the actual full backup image.

Construct two real native stores containing 8 MiB of CLDR/CRD text, 8 MiB of an existing gzip artifact and respectively 1024 or 2048 small objects. Seal journal, publish an ordinary snapshot, close, capture the source using native backup inventory, fully verify the frozen image. Native 4+2 pack protection is performed using native initialization, owned directories, real pack encoder, pack-ID checks and native decoder. Encode every other inventory file and the inventory itself together with DEFLATE and a separate 4+2 metadata envelope. Three metadata descriptors, each bound to a trusted descriptor SHA-256. Recover from four surviving local columns; verify their hashes and the reconstructed envelope, inventory and each logical file. Reconstruct each native pack from protected columns with no original pack fallback, verify native pack ID, then independently verify the entire backup image, reopen the restored native database, verify deeply, read three live objects and a snapshot range exactly.

| actual file allocation, bytes | segmented | loose |
|---|---:|---:|
| Frozen source logical files (count) | 13 | 4107 |
| Original native pack allocation | 17354752 | 16793600 |
| Original nonpack file allocation | 376832 | 17494016 |
| Coded metadata incl. descriptor allocation | 258048 | 1044480 |
| Complete coded domain file allocation | 26513408 | 26431488 |
| 3 × original capture file allocation (calculated) | 53207040 | 104632320 |
| Calculated reduction | 50.17% | 74.74% |

The full coded total is observed bytes on disk, excluding directory inode costs; the triple comparator multiplies original captured file allocation, including inventory, by three. A packed triple metadata baseline would narrow the loose-store reduction substantially; unit 216 already measures the same-metadata packed-triple comparator. All 30 two-column omission combinations (15 each) reconstructed the full inventory and passed native deep verification. Timing is descriptive only: timed restore portion begins after metadata decode; one loose case overlapped a separate compiler job. There is no latency/SLA claim.

**Reproduction:** copy both Go tests alongside the exact owner file; set ZEROS3_LZRC131_ROOT to root containing ingest84/corpus/real-cldr-crd-concat (SHA256 fc7efaec23fc7d6d3c9edfb76da30f76590d42af2a6314ad40b57ed461ed8cec) and ext94/exact-image-cache/a3.ext4.gz (SHA256 c26e86cd359da96b394480b2818f54d0a110fb9383cae190460b106d38fba33a), same captured inputs as the earlier native ingestion/volume families. Run Go 1.27 with GOMAXPROCS=2: `go test zeros3.go zeros3_backlog_seal199_test.go zeros3_backlog_coded218_test.go -run '^TestBacklogCoded218FullCapture$' -v -timeout 18m`. Initial compile-variable and missing fixture-root failures retained; final build/panel both passed.

**Remaining engineering:** The fixture preserves the original captured image's ownership/configuration and trusted descriptor hash as recovery context; it does not read original pack or inventory data to reconstruct files. This is not a portable disaster-recovery bootstrap yet. Physical domains are six directories on one device, not independent hardware. Metadata descriptor durability/publication, externally durable trusted configuration, independently discoverable recovery IDs, bounded streaming of large inventories, real domain failures, interrupted and resumed backup lifecycle, sparse physical allocation preservation and full native integration remain unresolved. No native format, policy, default, or live protection change. Keep metadata and pack parity under one atomic, authorized capture-generation publication only after proving those contracts.
