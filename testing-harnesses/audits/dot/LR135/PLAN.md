# LR135: Replay footprint versus I/O-facing window
Compare 16, 64, 256 and 1024 KiB on the selected MA207 source. Use warm
and kernel-advised cold native logs, one and four callers, whole logs
and verified resumed tails, and a larger log including mixed-size groups
over 1 MiB. Account for time, Go heap, ReaderAt calls and bytes separately.
Judge smaller windows only with exact whole StoreOpen holdouts. Distinguish
OS caching, application buffering and reducing replay work. Preserve
mechanisms that fail the end-to-end gate for future storage characterization.
