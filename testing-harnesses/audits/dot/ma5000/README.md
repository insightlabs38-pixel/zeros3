# MA5000: bounded names-only remote due probe

**Verdict:** EFFECTIVE for the isolated directory-probe overhead, with
the signed-loopback lifecycle qualified separately. This changes only
an advisory readiness boolean; no collector authorization, grace,
retry schedule, disk format or deletion decision changed.

- [MA4990](../ma4990/RESULTS.md) on an actual 16,384-entry ext4 directory
  measured 2.50→0.83 MB allocations and 9.06→4.93 ms in the isolated
  late/negative geometry. Early-hit results depend on directory order.
  Do not extrapolate this to a whole maintenance pass or provider I/O.
- From pristine DF123/124, the candidate and separately extracted stock
  predicate agree for fresh, quiet, grace-short-circuited, retired and
  consumed-marker states. The actual managed, signed loopback provider
  went from eight objects to five; all five retained bodies and
  deep verification matched.
- The five ordinary/race groups include actual grace after retirement,
  economic threshold cases, ordinary managed cleanup and closed refusal
  when the external registry is missing, corrupt or rolled back.
  Two focused retire-all controls passed.
- Ordinary receipts were reused. After exact scratch recovery, the
  focused race executable kept every intended group and TestMain,
  with the original test bodies and embedded engine intact. It is not
  an unfiltered authority-suite run.

Reproduction: `bash ma5000/run.sh`, then
`bash run-tools/accept-maintenance-remote-patch.sh ma5000` against the
pinned owner. Do not rerun a phase whose input/artifact receipt matches.
Both Linux executable hashes and the independent exact patch/inverse
are recorded in raw/build-patches.sha256.
