# MA200: Budget only the remote page fills a request actually owns

Follow LR132 with a narrow engine patch: one page lock across count and
acquire; charge missing pages only; skip unaffordable ranges without
dropping smaller later ranges. Do not change link shaping, object grouping,
response validation, page content/authentication, or on-disk state.

Verify existing ready and pending pages, concurrent duplicate submissions,
reservation drain, demand hits, exact body bytes and baseline-equivalent
limits. Calibrate both binaries against an A/A alias on a native request
transport with warm/sparse/dense and actual-pack holds over two shaped
links. Run native remote-cache and span suites under race.
