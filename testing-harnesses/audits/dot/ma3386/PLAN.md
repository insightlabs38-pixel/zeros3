# MA3386: test the DF104 byte-debt limit under multipart-only writes

The new consolidation check runs from object/history changes.
Multipart creation, part replacement and abort write the same
journal and can leave those overlays unchanged. Test ordinary
multipart-only traffic starting from a published generation.
Compare stock and a post-apply trigger using the exact same
debt policy, no extra sync on the request path. Verify retained
parts, aborted uploads, full replay, normal checkpoint reopen
and deep store validation. A deliberately small test floor does
not measure performance at the default 16 MiB.
