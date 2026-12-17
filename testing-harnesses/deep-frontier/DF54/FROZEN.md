# DF54 frozen confirmation h54 (written before any h54 input was fetched)

**Hypothesis.** In the online service (`serve -maintenance optimize`), a converged family-scoped optimizer slice
was treated as a complete pass and evicted every plan-cache entry it did not use, i.e. every other family's live
analysis (zeros3.go `g.pc.finish`, D54-D2). Fixing that, and sweeping the whole store after a pass that removed
contents (D54-D3), lowers steady-state online maintenance CPU at equal stored bytes, without growing the
disposable cache beyond a bounded amount or regressing reads.

**Arms.** base = DF53 close engine `zeros3.go` sha256 `2be3f56d…` (research/next 8d660e0d).
cand = engine `8380f482…` (D54-D2 + D54-D3 + regenerated rgProducerSource). Both built `CGO_ENABLED=0 go build
-trimpath zeros3.go`, Go 1.27.0, same host, one lane at a time, nothing else heavy running.

**Workload (code/lifelane.py, code/h54.sh).** 14-epoch signed-S3 lifecycle lane, `--online`
(`-maintenance optimize -maintenance-interval 0 -optimize-settle 1s -maintenance-keep-versions 2`, every
other setting default), the client requests passes until the optimizer queue is empty after each epoch.
Inputs: h54 corpus from `code/fetch54.py` (rule fixed in that file before fetching; families pdfjs-dist,
ace-builds, mathjs, less, plotly.js-dist; 8 releases each; plotly.js-dist tarballs as the compressed control;
`DF54_TGZ_PREFIX=wire-plotly`), plus the lane's seeded small/random objects. No package in h54 appears in any
earlier DF/F cohort. Repetitions: 2 per arm, interleaved base cand cand base. Median of the 2 reps per arm.

**Rules (all must pass; none may be changed after h54 data are seen).**
- R1 exactness: every lane read exact (the lane aborts otherwise); `verify -deep` OK at the end of every run;
  ZeroS3-retained versions per history key equal in both arms.
- R2 authoritative bytes (`alloc_auth`, st_blocks without plan-cache/remote-cache): final epoch cand/base
  within ±1%; every epoch within ±3%.
- R3 online maintenance CPU (server user+sys during convergence) summed over the 14 epochs: cand/base <= 0.90.
- R4 peak RSS (max VmHWM over the run): cand/base <= 1.05.
- R5 total allocation including caches: cumulative epoch-bytes (sum over epochs of `alloc`) cand/base <= 1.10,
  and final `alloc` cand <= base x 1.10 + 4 MiB.
- R6 current-object GET p99: median over epochs of the per-epoch cand/base ratio <= 1.15.
- R7 cold restart (epoch 7): first GET after restart cand <= base x 1.5 + 50 ms.
Development data (DF20 histories; 5-epoch screens in raw/dev) are not evidence for these rules.
