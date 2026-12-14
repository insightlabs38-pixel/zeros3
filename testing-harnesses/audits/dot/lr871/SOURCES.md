# LR871 source notes

- [Foundation, USENIX ATC 2008](https://www.usenix.org/legacy/event/usenix08/tech/full_papers/rhea/rhea_html/index.html),
  §§3–4: metadata and interior tree nodes use the same content-addressed
  store as data; a newly archived root is independent while identical
  descendants can be stored once. This is the closest architecture.
- [XLL, NSDI 2026](https://www.usenix.org/system/files/nsdi26-shawger.pdf),
  §§3–5: eliminating repeated storage work depends on tying both users
  to one file lifetime and recovery protocol. Here the proposed scope
  is one explicit multi-snapshot proof, not a shared write log.
- [MlsDisk, FAST 2026](https://www.usenix.org/system/files/fast26-xu.pdf),
  §§3–4: hashes bind metadata and state at a checkpoint, but sparse
  metadata lookup is specific to their block structure and TEE
  contracts. Neither their throughput nor their integrity contract
  transfers to ZeroS3.
- [Linux fs-verity documentation](https://docs.kernel.org/filesystems/fsverity.html),
  Introduction and Use cases: kernel-managed read-only Merkle verification
  can reuse already verified cached reads. The ZeroS3 placement has no
  such contract for ordinary named files; matching stat fields alone are
  not a replacement for fresh proof. Do not add platform dependencies.

The transfer tested here is narrow: determine how many physical leaf
and branch bytes survive adjacent real release files, and what could
be read only once *within* a bounded joint verification. Outside that
cohort, retain independent page proof. The current warm catalog already
deduplicates rehashed pages within one scan; the estimate is a ceiling
for cold or forced-full paths, not a new warm-path optimization. Source claims do not substitute
for the exact tree walk in the experiment.
