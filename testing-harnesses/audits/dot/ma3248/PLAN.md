# MA3248: One multipart reach step, not a full root row per session

A contiguous ordered run of upload sessions currently adds a large
manifest-shaped step and a duplicate pointer per session. The
manifest UUID map is then sized as if all those rows had manifests.
Run the same visitation loop behind one sentinel at the same point
between current and snapshot/history roots. No part is skipped,
invalid references still report as before, and journal/manifest
checks are not moved. Compare full scan allocations and exact
ordered observers, including across distinct-manifest analyzer
blocks (one manifest/block) and controls up to 65k sessions.
