# DF221 held-out plan (written before its data was fetched)

Development used brotli 1.1.0/1.2.0 and libuv 1.46.0/1.48.0 (PyPI sdists of Brotli and uvloop). The held-out project is
**cmark-gfm**, as the two newest releases of the PyPI sdist `cmarkgfm` carry it (third_party/), fetched only after this file
is committed. If they carry the same cmark-gfm, the newest and the oldest release since 2023 that differ are used. If the sdist
does not carry the sources, the held-out run is reported as not done; nothing else replaces it.

Protocol: `code/bench.py OUT 3 cmark` with the arms none, disk, remote (bazel-remote 2.6.4, zstd store) and zeros3, on the
frozen candidate, nothing else running; a BUILD file of the same form as brotli.BUILD (libraries, the cmark-gfm program, a
`dist` directory), written after the fetch without looking at any result. Steps as bench.py: cold, warm, next release, warm,
a comment in a header that every file includes, a changed source file. Medians of 3 interleaved rounds.

Expectations (each met or missed, reported as such):
1. Every arm gives the same outputs as arm none in every step, the program renders a Markdown file to the same bytes, and the
   cache arms hit exactly the same number of actions.
2. `zeros3 actions verify` is clean after each round.
3. Warm builds: zeros3 wall at most 1.25 times bazel-remote's.
4. Cold builds: zeros3 wall at most 1.2 times bazel-remote's.
5. Store after all steps: zeros3 at most 1.15 times bazel-remote's bytes on disk, and at most 0.75 times the disk cache's.
6. Comment step: zeros3 sends at most 5% of the bytes Bazel puts to it.
