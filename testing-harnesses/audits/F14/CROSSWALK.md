# F14 evidence crosswalk

## Revisions (zeros3.go blob in brackets)

| Revision | What | Engine | Audits that used it |
|---|---|---|---|
| `fc57cd2` | DF25 close | `91e88230` | (historical baseline in prompts) |
| `a477f50` | DF26 tested engine | `0480e15c` | F8, F10 (primary) |
| `6e24966` | DF26 close; audit branch base | `0480e15c` (= a477f50) | F7, F9 (primary) |
| `fcc250c` | DF27 qualified engine | `e92fe934` | DF27 qualification |
| `e8e86c5` | DF27 close (`DF27_SCHEDULER_EFFECTIVE`) | `e92fe934` (= fcc250c) | F11, F12, F13, **F14 primary** |
| `86b01be` | DF28 active: plan-cache reclaim, block counting, gate trim | `115cabb4` | provisional |
| `57b83ea` | DF28 active: F12-001/002/004 integrated | `4160778e` | F13 recheck, F14 recheck (provisional) |
| `a8fc90b` | DF28 active: resemblance-index rebuild | changed | F14 patch-fit check only (provisional) |
| `8915546` | DF28 active at F14's close: integrates the F14-001 patch (change lines identical) | changed | regression test and real-binary X3 PASS (`raw/p1/*8915546*`), provisional |

`main` stayed `2ac9caba` throughout. Nothing at `86b01be` and later is qualified; statuses marked "provisional" may change before DF28 closes.

## Audit results and what happened to them

| Audit | Verdict, close | Pin | CRIT/HIGH | Integrated since | Still open (M+) |
|---|---|---|---|---|---|
| F7 integrity/authority | COMPLETE `f25d853` | 6e24966 | none | F7-002 (DF27 `5b650e5`, verbatim) | none |
| F8 remote lifecycle | COMPLETE `f585174` | a477f50 | F8-001 CRIT, F8-002 HIGH | F8-001 (DF27, verbatim), F8-003; F8-002 docs only | F8-002 HIGH, F8-004 |
| F9 compression | LIMITED `17025b3` | 6e24966 | none | none (format research) | F9-006 |
| F10 performance | LIMITED `81734b5` | a477f50 | none | F10-001/002/004/006 by DF28's own code (provisional) | none after DF28 closes |
| F11 testing | LIMITED `1952fcd` | e8e86c5 | none | none (P1-P6 apply at both heads) | F11-001/002/003/009 |
| F12 architecture | LIMITED `81fcd65` | e8e86c5 | none | F12-001/002/004 (DF28 `57b83ea`, provisional) | none after DF28 closes |
| F13 competitive | LIMITED `eb9b916` | e8e86c5 | none | none | F13-001 (docs) |
| F14 synthesis | this directory | e8e86c5 | **F14-001 CRIT** (new) | none | F14-001 |

## Root-cause clusters (MASTER_FINDINGS.tsv column root_cause)

- **RC-A Remote liveness comes from the cold directory listing**, not from the store's authority: F8-001 (fixed for unreadable/damaged/sidecar-less stubs), F14-001 (lost stub+sidecar; open at the pin, integrated on provisional DF28 `8915546`), F8-002 (store copies share identity and bucket), F8-006, F8-007; economics F8-004/005.
- **RC-B Disposable caches outside one budget**: F10-001/002/003/004/006, F12-002/004/008, F11-005, F14-002.
- **RC-C Optimizer cost proportional to the store, not the change**: F10-007, F12-001, F9-006, F10-005 (write price), F12-003; DF27's failed CPU rule is the visible symptom.
- **RC-D Qualification gates not reproducible or red**: F11-001..009.
- **RC-E Cold codec and read-path headroom**: F9-002..013, F13-005..007.
- **RC-F Claim hygiene**: F9-001, F13-001..004.
- **RC-G Media-fault traceability**: F7-001 (test), F7-003.
- **RC-H Feature fences**: F7-002 (fixed).
- **RC-I Maintainability**: F12-005..008.

## Disagreements and how F14 reads them

- **128 KiB cold blocks.** F9-008 measured −1.0 to −4.5% stored on whole-read objects; F13 measured +23% page bytes and 1.7× decode for 4 KiB cold reads with whole blocks, and −0.9% pages only with prefix fetch. Both hold for their workloads. Decision: 128 KiB only behind prefix fetch, or for objects that are only read whole (ARCHITECTURAL_DECISIONS D9).
- **"F8-001 fixed" (DF27).** True for the three reproduced cases (rechecked on the real binary). The invariant behind it is not restored: F14-001 deletes a live body when the stub and sidecar are both gone. Fixing the reported cases, not the invariant, is the pattern to avoid for remote deletion.
- **Plan-cache yield (F10-002).** F10 proposed trimming in the space gate as the full fix; DF28 did that inside `spaceGate.admit`. F10's own tmpfs test now fails its precondition (the PUT is admitted), which is the intended outcome; the new risk is admission latency (F14-002, unmeasured).
- **Scoped slice cost.** F12-001 (re-pricing) and F10-007 (index rebuild and ranking) are two halves of the same CPU; DF28 has integrated the first and is working on the second at `a8fc90b`. Neither is qualified yet.
- **DF24 "stale verified content".** F7 disproved it for integrity; DF27 left the test hygiene open. F14 agrees with F7.
- **"gofmt clean" in DF receipts.** F11 is right (a test file has been unformatted since 2026-11-26); at `57b83ea` `zeros3.go` itself is unformatted too (provisional, may be fixed before DF28 closes).

## Not covered by F7-F14 (incomplete scope)

- Journal, ingest/CDC, locator internals, GC/repair, replication and HTTP request paths: inventoried by F12, not re-audited in F7-F14 (prior FB ADRs stand).
- Real cloud providers, slow links, clock skew, real power loss, real media faults: no audit ran them (all used a local `zeros3 serve` bucket, simulated faults, tmpfs ENOSPC, SIGKILL).
- Full root suite and full `-race`: not run by any F audit; DF27's own qualification is the latest (1871/0/233 at `fcc250c`).
- F9: grep/sed/BusyBox families, zstd/Brotli on new objects, authentic >32 MiB families. F10: GNU-hosted DF20 families, cold-read pricing, DF27 scheduler economics. F11: authority modes, full qualify.sh, 72 tag-gated tests run (vet only), crash-matrix mutation. F12: line-by-line review. F13: competitor re-run, prefix fetch in the real remote path, partial-block authentication.
- F14: did not rerun F9/F10/F13 measurements; reproduced only the remote-collect findings and the F11 gates. DF28 at `86b01be`/`57b83ea`/`a8fc90b` is provisional and was checked with focused tests only.
