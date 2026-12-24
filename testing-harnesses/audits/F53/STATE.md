# F53 state

Status: complete (F53_COMPLETE)
Owner token: 07f6b05e909fc1ee70fddbc0fbb9aac4
Lease: released 2026-12-24T13:04:23Z by the owner token; renewer stopped at 2026-12-24T13:04:23Z.
Branch: audit/f53-hardware-aware, directory testing-harnesses/audits/F53 only. Branch base 71678f1da (audit base used by F31-F52).
Engine pin: research/next d1a28c22c (DF164-DF167 COMPLETE and INTEGRATED; tested tree 5eca37281, engine blob
ca04c184dc20f8353691dccc71b1bb361f26540d; fast and authority gates pass per DF167 raw/gate.txt). DF168-DF171 were active and
unintegrated on the same pin: not depended on. Read at closure: DF168 (copy pricing of dead records), DF169 (locator spills
and index scans), DF170, DF171 touch none of the functions 0001 and 0002 change; research/next was still d1a28c22c.
Predecessor: F52_COMPLETE 7b0be7666 (lease released 2026-12-24T11:24:54Z, identity clean), verified at claim.
Parallel: the user authorized two audits at once (timeline 2026-12-24T10:00:24Z); F51 ran alongside, untouched.

## What exists
- patches/0001 (GF kernels): `git am` on d1a28c22c gives engine 6929c0059 (local branch f53-gf f0fe393bd).
  patches/0002 (medium scans): gives engine 482b676fd (f53-medium 84cffb876). Each applies, builds and passes alone
  (replayed in a fresh worktree; author and committer insightlabs38-pixel, no trailers). Together: regenerate the source
  map (testing-harnesses/z4/c1/srcmap.py) and rgProducerSource (ZEROS3_PRODUCER_UPDATE=1 TestDF45ProducerIdentity);
  done and tested in raw/tests/combined.txt.
- Binaries measured: raw/binaries.sha256 (lab-*.test = pin and 0001 with code/zeros3_f53lab_test.go.txt, tag f53lab).
- FROZEN.md (plan and its pre-measurement amendment), README.md, IDEAS.md.
- code/: prim, io, gf (standalone Go probes), e1_scrub.py, e1_damage.py, e3_protect.py, e4_repair.py, x1_trace.py,
  x1_model.py, summ.py, fetch_ho.py, srv.sh, sync.sh. Inputs are not in the repo: Go trees via the module proxy
  (raw/dev/corpus-go-trees.txt, checked by go mod download), npm tarballs (raw/heldout-corpus.txt, sha512 checked).
- raw/: dev/, heldout/, x1/ (trace and model output), tests/.

## Replay
Build stores as in code/x1_trace.py's helpers (srv.sh, sync.sh), `repack -apply -recompress`; then
`e1_scrub.py STORE OUT 3 pin=BIN cand=BIN aa=BIN`, `e3_protect.py`, `e4_repair.py`, `summ.py OUT`.

## Remaining obligations
None for F53. Adoption of 0002 (and optionally 0001) belongs to a DF with gates; IDEAS.md is not held work.
