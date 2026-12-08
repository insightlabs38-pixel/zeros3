# MA649: lazy root labels keep the win on stock DF55

Rebuilt the same six pinned releases once on stock DF55. Curl, jq and nginx; hot and mixed; two CPU pins and four variants; 1,440 exact dry report repeats plus 48 matching report and ordered cohort digests. All original candidate group counts matched (4 curl, 3 jq, 2 nginx for mixed; zero for hot). Each arm reused the exact same store seed and suffix order per pin.

- Direct Stringer only reduced allocation counts 4.35–5.54% and bytes 0.20–0.28%, with some cells slower than either A/A endpoint.
- Delaying root-label creation plus direct formatting reduced allocation counts 8.36–11.06% and bytes 1.21–1.96%; it was faster than both same-code anchors in all twelve DF55 cells (approximately 1–11% vs the faster anchor). Prior DF51 overlay's jq hot slowdown did not reproduce on closed stock DF55; that earlier result stands for its scope.
- Two patch variants preserved. Combined is the candidate **on DF55**, not selected on the historical stack or current active DF56. Exact dry matching is not native apply qualification. Verify signed live offload, downstream payloads and producer guard before taking this into a composed tree.
