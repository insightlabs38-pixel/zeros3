# MA1057: qualified exact NRC runtime changes

Clean patch against integrated DF65/66 097a411. Fold four config histograms into a traversal with unchanged floating-point accumulation order and tie order. Remove the reverse-pass context vector and fill the final normalized decode layout directly. Wire bytes, frame choices and reconstruction remain the same.

- Exact score/payload controls and Pythia F16 tensor slice matched stock. Five scoped and three race-enabled cases passed (native model history, retention/revert, cross-format aliases, and nonportable fallback among the focused checks).
- Standalone Linux amd64 and arm64 builds passed, hashes recorded.
- MA1055 leaf shows major isolated encode gain, not an entire object migration claim. MA1059 separately benchmarks whole real ZN7 objects with both unchanged arms wired in.
