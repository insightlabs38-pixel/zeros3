# LR28 reproduction

Linux/amd64, Go 1.27.0, Zstd CLI 1.5.7, Python 3, gzip and curl. Use several GB of physical scratch and the exact closed DF38 source hash, not this audit branch's historical root source.

~~~bash
bash /path/to/LR28/code/run.sh /path/to/zeros3-git-repository /scratch/lr28-empty
python3 /path/to/LR28/code/summarize.py /scratch/lr28-empty/raw /scratch/lr28-result
~~~

Fixtures: Lua 5.4.6, held-out 5.4.7, nginx 1.27.3, the first 4 MiB of the Zstd 1.5.7 release tar stream, deterministic unique/repeating inputs and a same-window raw-only tail. Release archives are SHA-256 checked, only streamed/decompressed and never unpacked or executed. Three Go threads were used. From the scratch root use LR28_FIXTURES pointing to fixtures and run code/fixed-core.sh only after other tests and measurements finish.

The same-binary lifetime control is separate from elapsed measurements. From a new frame-lazy scratch source with parse_test.go copied into the test package, run code/frame-heap.sh with a separate output path and LR28_FIXTURES set. It adds a test-only toggle and forces GC once in the raw-tail sink to observe live heap at that boundary.

For composition qualification, apply patches/qualified-composition.patch to clean detached DF38. Overlay the parse, frame, fse, and signed Go test files under distinct lr28_ names. Use the pinned DF38 testing-harnesses fixture data in that checkout. Set LR28_FIXTURES and run code/qualify.sh with a standalone output path. Existing forced economic Zstd admission is only a scratch-store signed proof; regular economic behavior is unchanged.

After qualifying the composed source under variants/qualify inside the scratch root, code/score-composition.sh runs the fixed three-pair native nginx comparison. Use it with the stock benchmark binary under tmp and do not run concurrent measurements. The simpler core-composition.patch deliberately excludes optional frame reuse and has its own exact-native test receipt.
