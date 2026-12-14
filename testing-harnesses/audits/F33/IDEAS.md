# F33 ideas (future work only; nothing here was built or measured unless it says so)

- **Rolling proof refresh (Pastiche-style sampling).** Today a proof either is young enough or
  is redone in full, so the re-read cost of a 7-day proof age arrives as a spike. Re-prove each
  generation the oldest proofs up to a byte budget (N bytes x interval / age) plus a small
  random sample, so every object is re-read within the age and cost is flat. Pastiche's
  analysis (~0.1 % sampled chunks for 1e-7 miss probability) bounds the sample size.
- **Remote pack cleaning (Cumulus alpha threshold).** Collect deleted nothing in every scored
  chain: offloaded packs stay partly live, so released generations free no remote bytes.
  Repack remote packs whose live fraction falls below ~0.5-0.6 (Cumulus' optimum depends on the
  storage/transfer price ratio), as a new object, then retire the old one through collect.
- **Single-pass restore verification.** Reader restore still hashes the image in artifactCheck
  and again while copying (the patch already removed a third pass). The copy loop checks every
  line; artifactCheck's image pass could be replaced by a completeness check on the restored
  directory.
- **Resumable restore into a partly populated directory (OpenZFS receive -s analogue).**
  Restore refuses an existing destination and a crash leaves `.restoring-*` to be redone from
  zero. Keep a progress marker and re-verify (hash) files already present instead of copying.
- **Block-level reuse for appended files.** Changed large files (segments, journals) are
  copied whole by the incremental capture. Append-only files could link the base prefix via
  reflink where the filesystem has it (not ext4) or store base+tail in the artifact.
- **Cross-object parity in a second fault domain.** The economics run (raw/repair) shows
  cross-pack XOR recovers any single lost pack at one parity object per group; it only helps
  against bucket-level loss if the parity lives in another domain, which ZeroS3 has no
  configuration for today.
- **Time-to-first-read from the artifact.** A reader restore copies the whole image before the
  first GET. Serving read-only directly from a verified artifact would make RTO independent of
  store size, but OpenStore writes (lock, journal); it needs a read-only open mode.
- **Power-loss evidence.** All crash points here are process-level. A CrashMonkey-style block
  recorder (dm-log-writes) on a disposable loop device would test the batched-durability
  ordering under reordering and torn writes; it needs privileges this environment lacked.
