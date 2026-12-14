# MA3234: Frozen timestamps versus the verified direct emitter

The proper control is MA3233's direct writer, which already allocates
no per-row date strings. Both arms use identical byte hints, escaping
and header values. 200 flat XML shapes per focus and race returned
exact bytes, including compound IDs, Unicode and empty/tail pages.
No current signed latency or grouping claim.

Renderer method medians at 1,000 rows were 158→115 µs curl and
181→129 µs libarchive (27–29% faster). Both still allocated exactly
one equal-size buffer. At 32 rows only 0.6–0.9 µs was saved, and
at one row differences were small.

Using the MA3230 cold conversion cost as a separate reference, the
renderer savings repay that conversion after about 5–7 repeated
1,000-row pages, or roughly 325–360 repeated 32-row pages. This
is not an end-to-end break-even: cache construction and selection
are excluded. Not a blanket win or an allocation improvement over
the direct writer. MA3239 evaluates the complete detached view under
actual engine-type membership churn.
