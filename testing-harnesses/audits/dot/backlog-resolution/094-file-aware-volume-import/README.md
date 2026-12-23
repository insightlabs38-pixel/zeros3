# F46: exact cross-modal sharing between ext4 volume images and file objects

**Substantial architecture research result, held for native volume/root integration; no cumulative work.** Independent DF135 owner `6a8f18084021014b79f5b379c56c77554baa746e`, pristine engine `09f279f0e8ef237400e423185b922abaf96ff9e2`. This follows F46's file-aware volume import direction: guest blocks do not normally align with file-level native content-defined chunks. Here we test actual ext4 files and physical allocation rather than synthetic extent geometry.

## Owned authentic-image fixture

Create two genuine 96 MiB ext4 filesystem images using official Debian e2fsprogs 1.47.2 (package bytes verified against [official published SHA-256](https://packages.debian.org/trixie/amd64/e2fsprogs/download), extracted locally without system installation). No kernel mount, loop device, privileged step, or execution of a guest file. Image A contains two actual Go source revisions, one compiled Go ELF release and authentic CLDR/Gateway CRD files (670 normal files); image B uses different source, executable and structured release histories (538 files). These are fully formed offline ext4 images with real workloads, not complete running VMs or arbitrary guest installations.

Read logical-to-physical leaf extents using userspace debugfs, independently compare every allocated file-byte span to the source file and image, verify holes contain zero logical bytes, reject overlaps and preserve every other physical image byte independent of the map. A maps 60,141,461 real bytes across 673 extents, B 60,172,997 across 541; both include genuine sparse ELF gaps (544,768/548,864 zero logical file bytes). Full image hashes, actual tool digests, file manifests, verified extent catalogs and raw debugfs outputs preserved. Recreating the fixture may vary filesystem metadata/timestamps/seeds; the recorded hashes name original images, not a claim of identical bytes after arbitrary future mke2fs invocations.

## Mechanisms

Physically publish each file's native CDC chunks in real ZeroS3 compressed/static packs. Compare incremental storage for the whole exact image atop those file objects:

1. Ordinary whole-image native CDC.
2. Native 4 KiB fixed-block chunks, with verified zero runs.
3. File-aware extent map reusing already-existing file CDC digests, including partial references when a content chunk crosses a guest extent or sparse hole. Encode exact image complements (metadata, padding, unused blocks and non-file contents) as their own CDC components.
4. Same, but join all nonzero complement spans into one logical stream before native CDC, then map exact component slices back to physical image locations.

All layouts serialize a complete ordered recipe: tag, length, digest, explicit slice offset when required; verified zero runs coalesced. Charge raw recipe bytes plus actual physical native pack sizes with record/index framing for all new distinct components. Common existing file packs accounted once. No unallocated-space data is silently dropped. The full 96 MiB image is restored from actual native packed components via native verified CAS and independently matched byte-for-byte with original image and whole SHA-256. Native publication validates every record. All maps come from owned immutable fixtures and separately verified source bytes.

## Results

| Image | Representation | Shared file bytes | New pack bytes | Recipe bytes | Incremental total |
|---|---|---:|---:|---:|---:|
| A | Ordinary CDC | 44,703,758 | 1,026,235 | 22,014 | 1,048,249 |
| A | Fixed 4 KiB | 0 | 26,829,858 | 541,550 | 27,371,408 |
| A | File-aware separate gaps | 60,141,461 | 67,123 | 56,089 | 123,212 |
| A | File-aware joined gaps | 60,141,461 | 20,832 | 57,327 | 78,159 |
| B | Ordinary CDC | 46,394,109 | 1,115,684 | 21,834 | 1,137,518 |
| B | Fixed 4 KiB | 0 | 27,891,855 | 537,630 | 28,429,485 |
| B | File-aware separate gaps | 60,172,997 | 53,707 | 48,943 | 102,650 |
| B | File-aware joined gaps | 60,172,997 | 17,483 | 49,941 | 67,424 |

Ordinary CDC already captures substantial file sharing. Exact cross-modal mapping nonetheless removes 92.5%/94.1% of **incremental** packed image storage versus that strong baseline, and roughly 4.8%/5.1% of combined file+image packed bytes (not 93% overall store saving). Existing file packs are 19.34/19.85 MB. Joining complement gaps matters: new pack chunks fall from 332/261 to 12/11 with the map only 1.2/1.0 KB larger. Fixed 4 KiB blocks preserve finer random-read geometry but fail to match existing file CDC identities; partial refs preserve the stronger identity.

Actual native component reads: 192 uniformly drawn exact 4KiB image ranges per arm, with per-request duplicate-component memo, output checked. Logical decoded amplification counts whole verified components and excludes physical cache/header effects.

| Image | CDC mean/p95 | Fixed 4 KiB | Separate gaps | Joined gaps |
|---|---:|---:|---:|---:|
| A | 24.61× / 64× | 1.25× / 2× | 15.72× / 64× | 18.69× / 64× |
| B | 24.08× / 64× | 1.23× / 2× | 16.35× / 63.57× | 17.80× / 64× |

Density does not prove suitability for latency-sensitive block I/O. Next evaluate native independently authenticated blocked records and exact range-aware source mapping; price extra physical bytes and small-range CPU/overfetch. Further constraints: immutable capture, exact complete image, verified components, authority root lifecycle/GC/repair, old-reader feature fence, incremental updates and atomic checkpoint publication.

## Literature and implementation boundary

- [Linux ext4 extent tree documentation](https://docs.kernel.org/7.3/filesystems/ext4/ifork.html): extents give file-logical to physical-block mapping; indirect, inline, unwritten, encrypted or unsupported data requires an explicit verified fallback.
- [Jin et al., SYSTOR 2009, VM image deduplication](https://www.ssrc.us/pub/jin-systor09.html) distinguishes workload-dependent fixed/variable chunking and OS homogeneity.
- [Clements et al., USENIX 2009, DeDe](https://www.usenix.org/legacy/event/usenix09/tech/full_papers/clements/clements_html/index.html) shows the attraction of block alignment for VM images; it does not answer cross-modal file object identity when CDC boundaries differ.
- [Richter's agentless virtual-disk-state thesis](https://www.cs.cmu.edu/~worichte/thesis/) explores file-level historical dedup alongside block storage; here the narrower exact byte-slice composition is verified.
- [libguestfs documentation](https://libguestfs.org/guestfs.3.html) describes read-only disk inspection as a future optional external producer lane. Keeping a complex filesystem parser outside the zero-dependency engine is attractive, with a strictly verified image recipe rather than trust in external metadata alone.

F46 still needs a native typed root, durable ownership of referenced components and a verified import/export boundary. Preserve this tested standalone architecture experiment; it is not evidence that ZeroS3 already supports arbitrary ext4 imports, live VM snapshots or block-device serving.

## Reproduce

Bundle contains fixture builder, extent verifier and native Go study. Put the ext94 directory beside the prior authenticated corpus paths from units 065, 070, 071 and 087. Build images using exact package versions and verified checksums; file manifests specify original content, extent maps specify actual observed geometry. Package downloads are unnecessary if the pinned tools are available locally. Go 1.27.0, exact owner engine.

```sh
bash build_fixture.sh
go test -c -o /tmp/ext94.test zeros3.go zeros3_backlog_ext94_test.go
ZEROS3_EXT94_ROOT="$PWD" GOMAXPROCS=2 /tmp/ext94.test -test.v -test.run '^TestBacklogExt94$'
```

All eight native physical layout arms passed whole-image digest and range exactness. The first compiler pass caught an unused import; its receipt is preserved. No production format or cumulative work.
