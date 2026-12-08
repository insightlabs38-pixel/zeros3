# F25 evidence ledger

Source 8d660e0d (DF53 close), zeros3.go sha256 2be3f56dada3d82e65cd23263fbb9f14a2eaa34dcdd52c5deaafd40c4e456001.
Lab binaries (test binaries of that tree plus the f25lab harness) hashed in raw/dev/lab_binaries.sha256; not committed.
Toolchain go1.27.0 (go.mod pin), every build GOTOOLCHAIN=go1.27.0 GOPROXY=off CGO_ENABLED=0. Disclosure: the first
`go version` in the repo auto-fetched go1.27.0 from the official Go proxy (sumdb-checked) before the pin was set.
Host: 4 vCPU cloud container; times are single-host, not production. Every lane: all versions read back and compared by
SHA-256 (whole and range), OpenStore + Verify(deep) ok (F25CHECK rows). Sizes were identical across repetitions.

| claim | receipts | result |
|---|---|---|
| Deep vs solid xz, dev pack bytes | raw/dev/*.ogc.{default,deep,strong}.r1.txt, *.ana.*.txt | jquery 1.9x, lodash 2.3x, coll 1.74x, caniuse 1.78x above solid |
| Delta coder gap, same bases | raw/dev/*.dc.deep.txt | zstd-19 with bases as dict: jquery -22%, caniuse -39%, lodash -27% vs engine |
| Plain primed LZRC frames | raw/dev/*.xl.deep.r1.txt | jquery -18%, lodash -21%, caniuse +110% (273-byte match cap) |
| F25-I001 hybrid, dev | raw/dev/*.xlh5.deep.r1.txt | candidate jquery -21.0%, lodash -27.4%, caniuse -3.2% (oracle best-of -21.3/-28.0/-5.9%) |
| F25-I001 holdout, frozen | HOLDOUT.md, raw/holdout/h-*.r{1,2,3}.txt | candidate_T vs engine: 15270/18487, 4379/5010, 2642/3183; spdx none |
| F25-I001 costs | raw/holdout/timing_summary.txt | decode 8 ms per 15.7 MB span (vuesfc, median of 3, range 7-10); encode 1.7% of optimize CPU |
| Record bodies allocation | raw/dev/d-jquery.ogc.deep.{meta,rg}.txt | 17 KB of data in 287 KB; with record groups 25 KB |
| F25-I002 holdout, frozen A | raw/holdout/phys_rg.txt, *.base.r*.txt, *.rg.r*.txt | physical 338.2K->304.0K, 305.2K->193.2K, 612.2K->547.6K, spdx equal |
| F25-I002 dev | raw/dev/phys_rg_dev.txt | jquery 987K->716K, lodash 542K->430K, coll 2164K->1919K |
| F25-I003 roots, dev | raw/dev/comp.dev.txt | vs engine roots: jquery -26%, lodash -7%, coll +4% |
| F25-I003 holdout, frozen B | raw/holdout/comp.holdout.txt | 477K->374K, 122K->80K, 150K->104K (engine roots -> component total) |
| F25-I004 MinObject | raw/dev/*.deepsmall.*.txt | no extra delta without record groups |
| Holdout root share | raw/holdout/h-*.ana.txt | roots indep xz 426K/177K/342K vs solid 333K/66K/68K |

Qualification (no native candidate): focused regressions, differential, mutants, race, fuzz, kill/recovery, source map,
reproducible zeros3 build: NOT RUN (no production patch). gofmt and vet of the lab harness: PASS. Exact readback and
verify -deep on every run: PASS. Malformed and truncated input for the prototype decoder: NOT RUN (lab only).
Signed HTTP: NOT RUN (no service claim). No HIGH or CRITICAL defect found.
