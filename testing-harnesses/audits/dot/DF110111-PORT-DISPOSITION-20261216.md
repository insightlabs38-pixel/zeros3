# DF110/111 audit: what to port, hold, or measure next

Owner is the read-only DF110/111 integration
aad58753eed8bee18da5e77d9fccb7a55d18a853. Nothing in this audit changes it.
Read the paired controls and apply one clean producer stamp. Do not stack
audit patches mechanically.

| Status | Evidence and practical decision |
|---|---|
| Clean port artifact | [MA4160 bounded Zstd complete-frame reserve](ma4160/README.md): exact regular/race and both Linux targets, 33 genuine restart ranges; no format change. [MA4194](ma4194/README.md) independently qualifies the combination with bounded sparse heads/dense fallback as one pristine patch; use one, not both. |
| Clean port artifacts | [MA4114 writer](ma4114/README.md), [MA4116 range copies](ma4116/README.md), [MA4064 paired signed read bundle](ma4064/README.md): distinct receipts; recompose safely if taking more than one. |
| Clean port artifacts | [MA4108 layout append](ma4108/README.md), [MA4066 token lookup](ma4066/README.md), [MA4080 row ownership](ma4080/README.md): CLR allocation cases, not a complete new CLR wire format. |
| Existing behavior is a baseline | [MA4152](ma4152/RESULTS.md): archive's selective raw-benefit rule matched full recode physical bytes on Pythia while writing 39% fewer pack bytes. Include this control before adding eager compression. |
| Keep as opt-in / narrow evidence | [MA4150](ma4150/RESULTS.md): fixed16 compresses and reads scattered windows with much less encoded input, but loses to fixed64 on some dense scopes. [MA4154](ma4154/RESULTS.md) rejected the tested per-region adaptive optimizer. |
| Hold for cold small reads | [MA4156](ma4156/RESULTS.md) reproduced ZN7 5.8–6.5× cold pack-source cost for two historical 4KiB request cohorts, despite warm reversals and genuine retention savings. [MA4172](ma4172/RESULTS.md) isolates decode window as the main win; small physical pieces still cost extra calls. [MA4196](ma4196/README.md) repeats on larger disjoint slices: narrower windows save 33–49% cold source, still 2.8–4.2× the CDC source. [MA4208](ma4208/README.md) isolates actual writer geometry; selection stayed unchanged at this profile. |
| Clean qualification requested by evidence | [MA4176](ma4176/RESULTS.md) tiny Parquet trailer cut cold native source 38–39% with unchanged allocated blocks. Basic 16KiB split moved bytes inline and harmed typed pages. [MA4190](ma4190/README.md) clean-qualifies threshold near-misses and both Linux builds; [MA4202](ma4202/README.md) and [MA4204](ma4204/README.md) measure external alignment; End-64 benefits genuine >64KiB footers at 64KiB, while small and full-footer requests complicate the choice. Await [real query traces](lr1012/PLAN.md). |
| Clean port artifact | [MA4168](ma4168/RESULTS.md) names-only reduced small signed model allocation calls, while materializing only selected ops did not consistently add a benefit. [MA4182](ma4182/README.md) is clean-qualified with full validation and catalog names unchanged. |
| Verify full-pack economics | [MA4170](ma4170/RESULTS.md) removed the per-entry sample index array and matched native estimates; indexing-only timing started from a different total-collection point. [MA4184](ma4184/RESULTS.md) qualifies measured full pack tradeoffs; [MA4198](ma4198/README.md) seals the fully-live guarded patch plus inverse; 16,384 is correctness-qualified, not an optimal threshold. [MA4220](ma4220/PLAN.md) tests both verified OS page states. |
| Likely reject unless a holdout reverses it | [MA4158](ma4158/RESULTS.md) same-assembly CLR pooling and [MA4174](ma4174/RESULTS.md) normalized-matching prototype did not beat native generic storage. [MA4186](ma4186/RESULTS.md) removes clipping bias and still loses to native generic on all three exact pairs. Close this direction for these holds. |
| Hold as a storage-only rewrite | [MA4206](ma4206/README.md) expands exact physical CAS IDs for live siblings: about 1.57 MB less sharing but just 213 bytes less unique payload, no ext4 reduction and 1.577 MB transient. Shape only for measured read need. |
| Harness candidates, not installed | [MA4200](ma4200/RESULTS.md) seals successful test logs; [MA4214](ma4214/RESULTS.md) separately checks executable+log recovery. [LR1020](lr1020/README.md) verifies OS page cache independently of serving cache. |
| Research only | [LR996](lr996/RESULTS.md) continuous newest anchoring lowered latest source input but rewrote much more; [LR998](lr998/RESULTS.md)/[LR1000](lr1000/RESULTS.md) show physically small inner frames and cache order are different tradeoffs. No API, default, or device-latency conclusions. |

Full item-by-item navigation: [audit handoff](DF110111-AUDIT-HANDOFF.md).
Statuses above describe branch evidence, not release integration.
