# Clean bounded history CLI output beyond 4,096 rows
From MA3604 retain only the bounded writer and route large
histories to it; small command output uses existing code.
Avoid relying on test switches. Verify actual persisted
archive history at and above the threshold via the real
compiled CLI, exact indented JSON and human text against an
independent stock schema oracle. Check the existing small
versions/restore/GC command, delete lifecycle across restart
and writer error handling. Both Linux builds. Heap gains are
output-path memory, not history decoder or full Rss claims.
