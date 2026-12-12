# DF79 ideas

| Id | Idea | Rationale | Next step |
|---|---|---|---|
| D79-K | Extend the `-keep-unchanged` proof to preset records | Explicit `repack -recompress` rewrites a coded pack whose raw record was already tried, and republishes it identical (D71-K, raw/df47.txt). The proof accepts only raw/DEFLATE codecs, so packs with preset records are always rewritten | re-encode under the kept context, compare stored bytes; measure on the DF47 shape |
| D79-G | Drop the Q60-1 pointer-argument workaround once the toolchain carries the `_panic` stackOff fix | go.dev/issue/82394 and 82917 (go1.28; backports to go1.26.13/1.27.6 unreleased) | rerun code/q60repro and the nogreenteagc+gccheckmark detector on that toolchain |
