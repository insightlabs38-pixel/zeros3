# MA1023: detached DEFLATE cell keys and correction scratch

All 72 native three-version cohort preparations preserved staged record bytes, roots, frame dependencies and complete/partial replays on jq, nginx and the controlled re-encode. Three isolated arms, a stack and A/A. In production-shaped real cohorts, stack-backed cell-key serialization cut total allocation **17% jq / 23% nginx**. Correction scratch reused between uses lowered allocation counts **27% / 34%**, with under 1% total-byte changes. Both kept identical keys and packets.

Reusing the coded cell buffer had no robust allocation benefit and a noisy nginx slowdown; timing spread in A/A makes a broad speed claim inappropriate. Select the first and third mechanisms only for independent clean MA1025. No change to page grouping, header estimation, source choice or stored bytes.
