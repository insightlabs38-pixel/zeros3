# Ideas beyond DF220

1. **Go 1.27's own gzip.** compress/gzip of Go 1.27.5 at the default level is not reproduced within a tenth on the toolchain's sources and packages
   (the lab's df220StdGzip), so such layers stay as they came; docker 29.10's builder layers are reproduced. A matcher for that compressor, as
   DF174 has for Go up to 1.26, would make those layers shareable.
2. **Faster rebuilds.** 69% of a rebuild is DF174's model of Go's match finder (raw/rebuild-profile.txt). Units are already rebuilt on four
   cores; keeping the matches of each unit in the recipe would trade some recipe bytes for most of that time.
3. **Owners with credentials of their own.** The engine has one credential; an owner's prefix narrows what it sees. Per-owner keys checked by
   SigV4 would make `-auth` of an owner's registry an access control, and the registry could pass a client's key through instead of holding one.
