# MA2342: allocate one exactly planned remote read index

Plan output row count and payload length from the already verified pack layout, cited dictionaries and first block headers. Then allocate one sidecar arena and write each header row and value directly to its fixed region. Retains the whole-pack digest proof, raw-record and per-block verification, full table parsing and dictionary selection. No serialized format change. Both aligned and shifted raw hash grids are tested.

Two native release-derived packs, two generated raw packs, two pack alignments, seven interleaved repetitions and A/A controls. All 1,792 builds emitted identical index bytes. The planned arena used 40–57% fewer allocated bytes and 48% fewer allocations on native packs versus stock, and 30–47% fewer allocated bytes than direct output plus header reuse. It kept MA2341's 26–29% savings in ReaderAt calls with under 1% change in bytes read. Raw controls used ~2–3% fewer allocated bytes, with no I/O change. Timing was workload-dependent, not a claim about full offload.

Retain the planned arena as the stronger writer candidate; MA2347 performs clean source/pack lifecycle qualification. Reproduce with MA2341 and pinned release inputs via `bash ma2342/run.sh`. Join the ordered raw compressed/base64 parts, decode and gunzip, verify SHA and run `python3 ma2342/analyze.py ma2342/raw/native.log`.
