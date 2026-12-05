import csv
def rows(n):
 return list(csv.DictReader(open("raw/"+n+".tsv"),delimiter="\t"))
cold={r["family"]:r for r in rows("native-timing-pairs")}
warm={r["family"]:r for r in rows("warm-pairs")}
scan={(r["case"],r["variant"]):r for r in rows("scan-deep-pairs")}
cli={(r["case"],r["mode"],r["entry"]):r for r in rows("cli-pairs")}
def diff(r,a,b,unit):
 return " → ".join(f"{float(r[k])/unit:.3g}" for k in (a,b))
def rat(r,n,lo,hi):
 return f"{float(r[n]):.2f} ({float(r[lo]):.2f}–{float(r[hi]):.2f})"
print("""# MA63: Derived planner cache accounting and I/O

**Verdict: EFFECTIVE.** Tested DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`, zeros3.go 93,687–94,289. The core change combines bounded encoder reuse and retained entry accounting. A separate bounded reader candidate qualified on warm plans. No authority data format/default changes were made on this branch.

## Full native plans

Cumulative allocations per optimizer call, not peak RSS. Cold paired selections, analysis work and encode counts match; warm plans, hits and writes match. Initial fixture opening/copy excluded.

| Native lane | Stock → candidate MB | Paired time ratio (range) |
|---|---:|---:|""")
for f in ("df32","text-wide","ladder-wide"):
 r=cold[f]
 print(f"| {f}, cold core | {diff(r,'stock_B','core_B',1e6)} | {rat(r,'median_time_ratio','min_time_ratio','max_time_ratio')} |")
for f in ("df32","text-wide"):
 r=warm[f]
 print(f"| {f}, warm reader only | {diff(r,'stock_B','reader_B',1e6)} | {rat(r,'median_ratio','min_ratio','max_ratio')} |")
a,b=cli["16","memo-exe","miss"],cli["640","memo-exe","miss"]
s=scan["8192","scan-batch"]
print(f"""
- **Budget correction:** in the 8 KiB same-pass and reopened replacement cases, stock denied the next entry; the patch accepts it without exceeding 8 KiB. A large-to-small replacement frees the old charge, and a failed directory creation no longer leaves a phantom 4 KiB. Reserve full temporary bytes against available disk; charge only final occupancy to the planner budget. In the real 1 MiB cap lane both engines stored 171 entries, skipped six and published the same 20 records; that lane did not reproduce the replacement-pressure win.
- **Encoder and reader:** on isolated 4 KiB writes, bounded writer reuse took 816 to 2.17 kB allocated with byte-identical persisted frames. Encoder spare buffers did not justify complicating the frame builder. The reader variant kept decoded data, size gating, checksums and authority results unchanged; it stays independently applicable, not silently bundled into the tested core. Warm allocation gains were clear; warm wall time was noisy.
- **Directory census:** skipping name sort alone was mostly neutral. Direct FileInfo batches at 8,192 files used {diff(s,'stock_B','variant_B',1e6)} MB, with time ratio {rat(s,'med_ratio','min_ratio','max_ratio')}. Native cache lifecycle passed. Keep as a separate candidate; no native throughput gain attributed to this alone.
- **Opt-in memo:** fresh CLI memo-hit speed did not reliably improve, unlike warm in-process key microbenchmarks. Memo creation had a lower paired median with shared executable hashing (16 objects: {rat(a,'median_ratio','min_ratio','max_ratio')}; 640: {rat(b,'median_ratio','min_ratio','max_ratio')}); state hashes matched. Keep optional memo prototypes separate; version only the disposable key. No default-policy change.

## Qualification

Normal and tight-cache native comparisons preserved plans, all 20 applied records, whole/ranged bytes and deep verification after reopen. DF24 cache lifecycle and C2 memo invalidation passed. Byte-exact encoded entries, sorted inventory, pressure and failure controls, bounded reader/encoder race probes, core native race, vet, single-file builds and exact patch reconstruction completed. Decoder and directory prototypes do not widen any safety or authority boundary. No full root suite or real media failure was claimed.

[Method](METHOD.md) · [Reproduction](REPRODUCE.md) · [Core patch](patches/cache-core.patch) · [Reader patch](patches/reader.patch) · [Native receipts](raw/native-receipts.txt)""")
