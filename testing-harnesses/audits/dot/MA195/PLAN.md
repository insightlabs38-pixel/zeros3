# MA195: Can exact early Bloom rejection survive native lookup?
LR129 made a partial-word check attractive below a few hundred thousand
keys. Qualify complete scalar and interleaved native locator paths,
including single and three-level states, 0/1/20/80% hits, and both sides
of the size threshold. Test size-gated and ungated forms and inspect
code generation before accepting any slowdown at large levels. The
predicate must remain byte-for-byte equivalent to the native Bloom bits;
the full digest remains authority. Preview is not a selected patch.
