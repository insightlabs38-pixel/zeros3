# DF195: deltas only where they beat the pack

Baseline research/next 63e85fbd (DF188-DF191, engine 6979dffe). Integrator of DF192-DF195 (integration and gates: last sections). KB = 10^3 allocated bytes, CPU = of maintenance.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. "Atlas" is in no branch; DF129, 132, 143, 152-155, 168, 171, 175, 190, 191 and the current source were used; perf-book was not consulted.

## What was wrong (cost map on the pin, raw/dev.txt)
- `serve -maintenance optimize` plans deltas for every family. Since DF152 packs store what a family repeats once, so **for most histories the plan costs 1.2 to 3 times the CPU and twice the writes of packs alone, and the
  store ends up to 21% larger** (held out: gateway-api 70%). Six collections in one store: 17.9 MB with the optimizer, 16.9 without.
- Deltas do pay for machine code (esbuild -23%) and for large bundles (GitHub's API description -52%, plotly -32%, TypeScript -25%).
- What the optimizer makes of wheels was written as loose files that do not compress, and stayed outside the packs, which are searched for repeats, for good.
- An optimizer slice could fail a change because a record that nothing needs any more still stood on its content (DF129 saw it; it is DF191's failing `TestDF152ArchivePlan`).

## What was built (zeros3.go: `packHeld`, `deadBlockers`, `maintPackLoose`)
1. **Admission by family, before any delta is matched.** From the fingerprints discovery has anyway: what do the members add to their pack? Less than 5% of their size and less than 16 KiB each, in a family that fits one pack
   (32 MiB of distinct content): no deltas. Only slices of the scheduler ask. `authority optimize`, profiles without read price, and contents that have a record go on as before.
2. **Opaque loose files enter a pack** after four days, from 1 MiB on, once.
3. **A change that waits is no failure**: it is reported with the record in its way (DF41's list) and planned again when that is collected.

No format, feature, flag or stored form is new. Reports have `pack_held` and `waiting`.

## Held-out results (code/HOLDOUT.md, fixed before each fetch; raw/holdout.txt; new against pin, both with the optimizer; means of two runs, development: one)

| | CPU | written | end | mean |
|---|---|---|---|---|
| development mix, all kept / last releases kept | 0.60 / 0.64 | 0.56 / 0.63 | 0.96 / 1.03 | 0.94 / 0.97 |
| **set 1**, all kept / last three kept (not the final rule) | 0.70 / 0.59 | 0.68 / 0.61 | 0.98 / 0.96 | 0.97 / 0.97 |
| **set 2**, final engine, all kept / last three kept | **1.00 / 0.84** | 0.85 / 0.84 | 1.01 / 0.92 | 1.01 / 0.99 |

- **Set 1 missed for one family**: babel alone ended 17% larger. The 16 KiB a member came from that, with set 1 as development data from then on; set 2 confirms the final engine.
- **Set 2 misses the bounds for CPU (0.75) and writes (0.80).** Wheels are three quarters of that mix, and the optimizer had little to waste there: it costs 22 CPU-s, packs alone 19. How much is saved follows the share of small text.
- Families alone, set 2: the four that outgrow a pack within 2%, istio's CRDs -28%, wheels level. **mathjs misses: 463 instead of 430 KB (+8%)**. Set 1: wheels of cffi -8%, gateway-api -40%.
- Reads (raw/reads.txt): with all caches empty level; with the packs' reference pages in memory p50 level on set 2 and half as long for the text families of the development set.

## Tried and not kept
- Shared prices in the serving planner (DF152's open idea): promop -25%, but esbuild +4% and three +6%, and no CPU is saved.
- One verdict for each content: a family split between pack and deltas takes more than either (vue +13%).
- Without the limit of a pack's room the large bundles ended 6 to 110% larger.

## Limits
- One host, in-process lab with a moved clock. The verdict rests on sampled fingerprints; three constants, chosen on 16 families and corrected on one.
- Deltas that earlier builds made stay. A family that grows past 32 MiB is planned whole at that moment, as the pin would have done all along.
- An explicit `authority optimize` still plans every family, with the costs above.
- Tests: raw/tests.txt. Planted defects: raw/defects.txt.

## Integration of DF192, DF193 and DF194
All three were READY on the common pin with released leases: 91bd703f, 30a51f59, 79ccaa5a. Each keeps its own report. Every line a branch added was looked for in the result; what is missing was reconciled as below.
- **Allocations.** DF192: section 16e2b, `plan-cache/kin`. DF193: 4b7, pack codec 17, feature `packcode`. DF194: pack codec 16, feature `packref3`. DF195: none. All feature lists hold both.
- **History.** DF192 and DF194 are merged. DF193 is one commit (9a9967b0), equal to a merge in content: its history holds a 5 MB wheel, which stays out of research/next.
- **Static coder.** DF194 primes it with an anchor and reads columns by codes of the page; DF193 had split the same functions. `lz` and `sequences` now serve both; prices are set in one place.
- **Nominations and admission.** A slice that borrows contents (DF192) judges them like its own, so a match in a family that its pack holds costs no plan: releases under digest names end 15% below the pin with 13 changes instead of
  the 119 of DF192 alone. A slice sees at most four relatives, so of a very young family it can still plan one. DF192 marks a base of another family as live; this part's own mark for that was dropped.
- **Code records stay on.** DF193 left the choice: 5-13% smaller stores of native files, but their cold reads take 1.2-1.9 times as long. `packCode` is the switch in the source.

**Integrated engine against the pin** (held-out families in one store, text, wheels and machine code, all kept, two interleaved runs; raw/integration.txt): **store -10.6% at the end, -9.8% on average, maintenance CPU 0.97, written 0.85.**
Reads with the packs' anchors and pages in memory: 4 KiB and 1 MiB 21-29% cheaper on average. **With every cache empty those are 12-16% dearer and whole objects 37%; whole native binaries of 10 MB take 1.9 times as long (p99 35 to 67 ms), warm or cold.**

`TestDF195GroupLifecycle`: a program under an unrelated name becomes a delta on its relative, its chunks code records; documents named as badly stay in their pack, which is read by the unit; crash, deletions, rewriting; every byte
compared, whole and in ranges.

## Gates (raw/gate.txt): both clean
Commit 38d14d99, engine e687561e; the commit after it holds only this report. Each gate was started once.
- `scripts/validate.sh fast`: exit 0, 231 s; 3009 selected, 2717 pass, 292 skip, 0 failing.
- **`scripts/validate.sh authority`: exit 0, 1001 s**; 3412 selected, 3130 pass, 282 skip; natively 125 selected, 114 pass, 11 skip; 0 failing, 0 unexpected skips. `TestDF152ArchivePlan`, which failed DF191's gate, passes; it depends on a random
  set, and 120 fixed sets give no refusal (pin: 3).
- 305 of 3537 tests have no recorded cost (8.6%, limit 10%). Not run: race lanes beyond the named tests, root-qualify, qualify.

