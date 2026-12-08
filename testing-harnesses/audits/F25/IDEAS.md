# F25 ideas (stable IDs)

F25-I001 Hybrid delta frames (XLH). A delta frame keeps the engine's pure copies of at least L bytes as operations and
codes every other target byte as one LZRC stream primed with the frame's own copy-source base ranges (merged, widened
1 KiB); per frame the encoder keeps the smaller of this and the engine payload (L in 16, 256, 1024). Short matches the
8-byte-anchor matcher leaves as literals are found against the bases. Status: lab prototype, exact on every frame.
Dev delta payload (candidate, receipts *.xlh5*) -3.2% caniuse, -21.0% jquery, -27.4% lodash; frozen holdout -17.4%, -12.6%, -17.0% (3 of 4; spdx has no deltas).
Dictionary bytes read on holdout = 1.01-1.03x the engine's copy reads. Store-level share of pack bytes 0.2-0.6% on holdout, 8.7% on jquery.
Missing for production: a new XD frame mode and feature fence, decoder bounds, fuzz, the planner pricing it.

F25-I002 Record groups by default. The existing opt-in record groups (`-record-groups`, `authority groups -enable`,
feature `recgroup`) remove the 4 KiB file per authority record, and the planner, which prices records by that file,
then builds many more small deltas. Holdout physical bytes -10.1% typebox, -36.7% vuecore, -10.5% vuesfc, 0 spdx
(frozen addendum A, 3 interleaved rounds). Dev: jquery -27%, lodash -21%, coll -11%. No code change: a default and
format-fence decision (older builds refuse a `recgroup` store). Planner-modelled cold 4 KiB read: +62% typebox, +10%
vuesfc, -5% vuecore (model only, not measured).

F25-I003 Component-primed roots. Roots (pins and never-delta CDC objects) dominate every holdout store (pins 469K of
523K on vuesfc). One LZRC component of the chunks shared by two or more roots (average 128 B) primes each root; the
component is charged once. Frozen holdout (addendum B) vs the engine's root record bytes: vuesfc 477K -> 374K (-21.5%),
vuecore 122K -> 80K (-34.0%), typebox 150K -> 104K (-30.5%); exact, identical on a second run. Dev vs the engine's
roots: jquery -26%, lodash -7%, coll +4% (a heterogeneous collection shares little). Missing for production: a read must
hold the decoded component (206-475 KB here; cacheable); a component pins bytes for every root that uses it, so it
needs rebuild-on-delete under DF47's live-cover contract and per-store scope (no cross-tenant sharing); format, fence,
bounded decode, fuzz, planner pricing. This is the largest lever found.

F25-I004 Small-object eligibility is not the limit. MinObject 4096 excludes 216 of 269 lodash contents from
discovery, but lowering it to 256 selects no extra delta while records cost a 4 KiB file; with record groups it adds
some (lodash 44 -> 76 deltas) at about the same physical bytes. Negative on its own.

F25-I005 Tarball families need canonical streams. spdx and moment release tarballs gain nothing under deep (gzip
members are incompressible); the existing strong path (canonical tgz) took moment 6.79M -> 2.50M. Already shipped;
noted only because the default and deep policies leave it off.
