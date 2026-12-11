# MA1215: qualify direct read-index output independently

Keep the exact DF69/70 writer as a test-only comparator. Clean patch
reads blocked table and referenced dictionary bytes into their final
output range; no raw, parser, lookup, producer or offload-request
semantic change. Compare exact index bytes and allocated bytes across
the same real raw/DEFLATE/LZRC fixtures, preserve signed range checks,
offload/recall lifecycle, producer identities, race and Linux builds.
