# MA4948: actual checkpoint reopen, hold the sized stats candidate

An unchanged durable store had 640 folded keys and eight retained versions per key. Each reopen checked the selected generation and retained values and visited all 640 rows. Six rounds rotated the sized callback between two independent stock controls, in both normal and race builds. Both exact lanes passed, including executable and input hashes.

Stock pooled median vs sized: normal wall 11.493→11.731 ms, CPU 12.806→13.734 ms (one win against both controls in six rounds for each); race wall 85.568→84.366 ms, CPU 100.088→96.046 ms (three wins each). There was substantial stock-to-stock spread. Exact parity and a favorable race median do not show material systematic startup harm, but the normal result and the earlier smaller-row probe do not clear a conservative startup neutrality gate either.

Keep the separately qualified MA4934 streaming patch. Preserve the unqualified MA4946 generator and checks as an alternate, not as a recommended patch. A future projection study should leave the original checkpoint reader and similarity hot path byte-for-byte unchanged rather than changing existing production callsites for this additional allocation saving.
