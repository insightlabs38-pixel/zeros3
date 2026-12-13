# Whole and ranged signed reads with separate packed-locator edits

Compare stock, lazy CAS, primary-only serving window, and both.
A window only needs the first hot sealed location; the existing
primary resolver must give the exact same first location as the
full alternate list. Checksums, end-to-end bytes and fallback are
not changed. Opt-in windows remain opt-in.

Attach ordinary valid rooted authority objects to the frozen
three-release pack store and deep-verify before timing. Require
all signed whole/range responses exact. Exercise default reads
and enabled windows; count actual window hits in separate runs
so the atomic instrumentation cannot influence timing. Fewer
lower-level probes are not necessarily a whole-service speedup.
Keep the explicit miss control from MA2783 and reject any large
regression in the signed or window holdouts.
