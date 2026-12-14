# MA3111 · Exact history-page compression on official release histories

Build real stores from six pinned curl release trees and two held-out
CMake releases. Compare changed-only synchronization with deliberate
republishing of unchanged curl paths. Sample paths deterministically
without extracting archives. Verify every retained count and current
body and make a real namespace checkpoint.

Replay the *exact existing history pages* through shadow bounded DEFLATE
groups of one, four and eight pages. Include framing and directory bytes,
measure ext4 allocation, verify every recovered page, and charge full group
decoding per sampled point read. This is not a format proposal, CPU claim,
or estimate of complete store savings.
