# DF240: cores and memory of the host lent to the large movements of a running server; patches applied by stream

Contributor slot 1 of DF240-DF243; DF243 integrates and runs the gates. Pin research/next 04a60687 (DF236-DF239, engine 3f1561c4). Candidate ba2d4f1d.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, loopback; cgroup v1 (no quota). MB = 10^6 bytes. Raw numbers: raw/costmap.txt.

## What was missing (cost map on the pin)
- **Online exports coded on one core by design.** `exportArchive` passed one worker "as for bundles", a workspace export afar asked for none; `patch create` took four whether or not
  anybody else waited. A workspace export of 33k changed files: 64 s on one core online, 22 s offline with four, the same bytes. 87% of it is the LZRC coder.
- **Patches held whole by the client** and refused above 1 GiB: a 900 MB patch took 1.74 GB of client memory (DF210's ceiling). The server already spooled.
- **The file tree client holds the whole map** (DF197): 348 MB for an unchanged sync of 200k files (offline 105), 923 MB for an import (offline 224).
- Compared, not taken: descriptor passing of immutable packs to local readers (SCM_RIGHTS, mmap: a pack holds other owners' records and many records are coded,
  so only an administrator could have it; loopback reads give 350 MB/s); zoned or declared device geometry (no such media, packs are already append-only);
  a bounded tree client (needs a streaming batch and a lazily read map in 16za/16zv; see Limits).

## What was built (zeros3.go 16zz5; 15n, 16zj3, 16zz)
1. **A host budget**: cores as the runtime counts them (GOMAXPROCS, which follows a container's CPU quota, read anew each time) and memory as the least of
   GOMEMLIMIT, the cgroup's limit (v2 `memory.max` of the group and its parents, v1 `memory.limit_in_bytes`) and the host's. Discovery's `host` says it, with the loans.
2. **A lender of workers** (`coreLender`, per store). Each online export keeps its one worker; more are lent one block at a time, at most one fewer than the cores over all exports,
   only while no S3 request has begun within 100 ms (`lendQuiet`), the scheduler shows no waiting (runtime/metrics `/sched/latencies`: under 2% of wake-ups waited 1 ms),
   and the live heap and the loans stay below half of the memory budget (96 MB a loan for LZMA, measured +88 MB a worker). A loan is given back when its block is done
   or when its worker has had nothing to do for `lendRetry`. Archive exports, workspace changes and patch creation of a server borrow; offline work and requests that name workers do not.
3. **`archiveLent`** is `archiveOrdered` with loans: results are emitted in their order, so a file is the same byte for byte whoever coded its blocks.
4. **Patches by stream**: `patch apply` sends from the file (stdin goes to a nameless temporary file), read once for the request's SHA-256 and once as it is sent; the server
   takes up to its free space (`patch_max_bytes` 1 TiB in discovery; a server without that field is taken to take 1 GiB, and the client says so before it sends).

## Measured (raw/export_ab.jsonl, 2 interleaved rounds; raw/patch_stream.txt)
| workspace export online (lzma) | alone, s | beside S3 GETs, s | GETs of 64 KiB: p50 / p99 ms | GETs of 16 MB, 2 clients: MB/s | server peak MB |
|---|---|---|---|---|---|
| pin (one core) | 79.3 / 82.7 | 73.0 / 79.8 | 0.22 / 0.50, 0.27 / 0.67 | 1357, 1248 | 380, 378 |
| **lent** | **24.3 / 25.4** | 30.3 / 37.3 | 0.24 / 0.63, 0.26 / 0.67 | 1325, 1229 | 911, 904 |
| always lend all cores (control) | 20.6 / 21.1 | 26.8 / 24.5 | 0.27 / 27.2, 0.26 / 30.2 | 448, 475 | 996, 708 |
Without an export the 64 KiB GETs were 0.52 to 0.69 ms at p99. Every export of every arm equals the offline file (cmp). The first policy, the scheduler's signal alone
(raw/export_ab_schedonly.jsonl), was 2.7 times faster but let p99 of the small GETs rise to 29 ms: lent blocks of LZMA hold a core for seconds, so loans now wait for S3 to be quiet.
Patches: 1.5 GB applied with 16.8 MB of client memory in 11.8 s (pin: refused; 900 MB: 1736 MB); both results exported again equal the source's SHA-256.

## Costs and limits
- **Memory:** a lending server peaks higher (910 MB here against 380), within the budget rule; on a host of 512 MiB about one loan is made.
- **While S3 clients are served, an export goes at one core,** as before, even if the cores are idle: the signal is requests, not CPU. Native requests (`/_zeros3/`) do not hold
  loans back; the scheduler's signal covers them only in part. Online `patch create` now goes at one core while S3 is busy (it took up to four).
- No soft memory limit is set from the cgroup; GOMEMLIMIT stays the operator's. One host, loopback; no cgroup with a quota was available to test.
- **Tree client not changed.** Its memory is the batch's work records (124 MB of small contents, 117 MB of records for 200k files) and the map held as rows;
  bounding it needs batches spooled as they are made and a map read by digest from the kept file. DF210's in-memory application of patches by the client is gone;
  DF211's single core is gone for idle servers, its memory is not reduced (a loan adds about 88 MB).

## Proof
- 5 tests (TestDF240Lender, HostMemory, ArchiveLent, OnlineExports, PatchStream) and 20 neighbours, both storage modes, race on the lender, loans and exports (raw/tests.txt).
- 12 planted defects, all caught; one ("an idle loan kept") only after a case was added (raw/defects.txt). **No gate was run, by assignment.**

## For DF243
- **Taken:** section 16zz5 (`HostBudget`, `hostMemory`, `cgroupMemory`, `coreLender`, `lend*` variables), `Store.lender`, discovery `host` and `patch_max_bytes`, `archiveLent`,
  `archiveOptions.lent/lend`, `exportChangesLent`, `patchMaker.lend`, `patchSendFrom`; `patchMaxBytes` 1 TiB. No store or archive format, feature or journal record is new.
- **Seams:** `writeArchive` content loop (DF243 adds record collections to archives: only the worker count changed there); `ServeHTTP` notes S3 requests for the lender.
- Source map regenerated (srcmap.py has the new entry); producer sums are not (TestDF45ProducerIdentity until then). Costs of the 5 new tests: raw/tests.txt.
