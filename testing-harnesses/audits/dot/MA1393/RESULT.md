# MA1393: signed ranked windows across a live pack swap

Compatibility test for the experimental MA1391 reader. Start a signed LIST that has taken its pack snapshot and selected a window. Hold it before reading, run real online maintenance to the locator swap, and prove the old live source pack still exists while that serving operation holds its epoch. Release the request, compare exact XML, and require real unlink after the operation finishes. No candidate writer changes during online maintenance.

Normal and race runs each replaced one source serving the held page and retired four packs. The held read completed using its prior verified window; it and eight subsequent signed requests matched the baseline body. Deep verification passed and no serving descriptor references were leaked.

The initial test wrongly required physical unlink before releasing an active request; ZeroS3 correctly deferred it. That observation and the original fixture are retained, not presented as a product defect. This covers the realistic swap/reader-grace interaction. The bounded reader and key-ranked writer remain experimental, not a default patch.
