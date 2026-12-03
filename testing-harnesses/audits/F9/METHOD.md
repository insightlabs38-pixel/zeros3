# F9 method

## Sources and environment

- Primary source `6e2496619e7ff0a93f32c761176511223993fc01` (DF26 close on `research/next`; engine identical to
  DF26 tested `a477f50`), built in a detached worktree. A second detached worktree at the same SHA held the LZRC
  encoder experiments (code/experiments/*.diff). The audit branch engine was never built or edited.
- Provisional triage only: `research/next` `f3151e1` (DF27 active). Its zeros3.go diff from the pin touches no
  LZRC, XD, windowed, canonical or plan-cache code.
- Go 1.27.0 linux/amd64; Python 3 stdlib `zlib` and `lzma` (liblzma) as reference coders, never engine runtime.
- Intel Xeon 2.1 GHz, 4 vCPU, 15 GiB, ext4 on virtio. Go harness runs overlapped with Python reference runs in
  this container, and another audit ran concurrently: every timing is co-located and indicative. Byte counts
  are exact and deterministic.
- Inputs: SHA-256 in raw/inputs.sha256. Panel objects come from DF23 `corpus.tsv` and DF25 `panel.sha256`; the
  JSON families from DF20 `fixtures.tsv` (npm registry, wire and object hashes verified). data.gharchive.org,
  busybox.net and ftp.gnu.org were refused by the egress proxy (403, not retried), so caniuse JSON, ripgrep 14.1.0
  and zlib 1.3.1 tar stood in on the panel, and grep/sed/BusyBox families were not run.

## Part A: matched codec accounting

- code/zeros3_f9_codec_test.go cuts each object two ways: fixed 64 KiB blocks over the whole object (DF23
  refcodecs geometry) and the engine's CDC v1 chunks split into 64 KiB blocks (codec 6 geometry). Every block is
  coded by Go DEFLATE-6 (`packDeflateLevel`) and LZRC (`newLZRCEncoder`, encoder knobs only) and decoded back
  and compared; lzrc-whole codes each object as one block (same-coder restart oracle). F9_BLOCK changes the
  block size of both cuts (256 KiB run).
- code/refcodecs_matched.py codes exactly the same blocks with zlib-6/9 and raw LZMA1 (lc3 lp0 pb2) at presets 6
  and 9e, plus whole-object LZMA2-9e and DEFLATE-9.
- code/table_a.py applies one charging rule to every coder: per block min(coded, raw) ("min"), and the codec-6
  record rule (36 B header + 36 B per block, record kept only if it saves 1/16) on CDC records ("record"). It
  joins DF23's zstd-19/Brotli-11 cells only where DF23's zlib-6 and LZMA-6 cells equal ours byte for byte.
- code/lzma_config_probe.py runs liblzma at LZRC's own match-finder settings (hc4 depth 16 nice 48) and variants,
  to separate search from parse and modelling.
- code/entropy_headroom.py bounds a semi-static literal model from DF23's attributed parse receipts.
- Encoder hypotheses were tested by editing the experimental worktree only and rerunning the codec harness; the
  unchanged decoder had to reproduce every block.

## Part B: delta and residual frontier

- DF25's lane harness (`TestDF25Build`, `TestDF25Lanes`, tags df25bench,b6bench,b5locality,b1rangeexperiment)
  built the yq, TypeScript JS, caniuse JSON and mime-db families on disposable stores under the `cdc`,
  `ex-archive` (exact copies only) and `def-archive` (default, residuals on) lanes. DF25's `cold.sh` moved every
  pack to the cold tier and recoded it (LZRC, 64 KiB records) and reported allocation; code/cold_rb.sh is the same
  script with the record block size as a parameter (32 and 128 KiB runs).
- code/zeros3_f9_delta_test.go opens a copy of each cold store, lists authority records, and for every XD delta
  decodes each frame with the engine's own parser (`xdParseHeader`, `xdDecodeFrameWith`, `xdInflateDict`). It
  reports copy, residual and literal coverage, raw program sections and the frame programs re-coded by DEFLATE-6
  and LZRC frame by frame (independent) and joined per record (a bound), and dumps the sections.
- code/delta_oracle.py computes the LZMA-9e conditional oracle size(lzma(B‖T)) − size(lzma(B)) for each delta
  given its actual bases, LZMA-9e of the shipped program sections, and solid and 64 KiB-block LZMA for pins.
- code/zeros3_f9_wpair_test.go runs the windowed encoder (`dwDcoreWEncode`) on the engine's chosen yq pairs;
  code/zeros3_f9_window_test.go lowers `authWindowMin` to 1 MiB inside the DF25 lane harness.
- Nomination cost reads the lane receipts' planner reports (options, trial encodes, applied, seconds); DF25's own
  receipts for random and compressed families are cited as historical evidence from DF25's tested source.

## Part C: canonical streams

- code/zeros3_f9_canon_test.go copies the DF25 ts-tgz CDC store and runs Optimize twice in plan mode and once
  in apply mode under the default archive policy and a structural archive policy (AllowDelta, AllowRep,
  Canonical, Splice, Executables), recording wall, rusage CPU, /proc/self/io write_bytes, canonical seconds and
  plan-cache reuse. Source inspection traced why the second pass reuses nothing.

## Classification and limits

- R: real engine CLI or lane harness on disposable stores. M: engine functions in an audit harness. O: Python
  reference or oracle. S: source inspection. Each finding names its classes.
- Oracles are bounds, not achievable targets: solid streams and record-level joins break independent reads.
- No user store, remote bucket or paid service was touched; no secrets were read or logged.
