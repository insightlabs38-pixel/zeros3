# LR402: sorting COPYs helps fragmented whole-window restores

Advance measured native attribution, not a default. The experiment replays real native ZW3 records with unchanged byte/operation validation and per-frame/whole SHA-256. All 192 reconstructions agreed. Same FIFO size, no pack rewrite. Controls include natural chronological nginx and curl releases, a legal jq member reordering, plus deliberately striped copies.

- Default planner-size 32-page view: logical base bytes fell 85.8→54.3 MB for curl (−36.7%) and 37.0→25.9 MB for nginx (−30.1%) with whole-window sorting. Repacked jq rose 2.1% and the 256-page view saw no gain. At a two-page view, the read savings approached 88% for curl/nginx, but that is not the configured 32-page case.
- Per-segment reordering reduced extra heap but barely helped the 32-page real controls: −2.1% curl, −3.2% nginx. It cannot fix separate-segment churn of the striped control.
- Whole-frame sorting allocated ~40% more curl and 28% more nginx at 32 pages. In-memory time was mixed. These are actual bytes returned by the base ReaderAt, not physical device or local pack bytes. Fragmented data and cache pressure decide the opportunity, not merely more COPYs.
- Follow-up MA1051 uses a capped compact queue, optional disorder gate, fewer borrowed references and the same archive under native signed whole and unchanged range reads. Keep if pack bytes, not only logical page reads, improve without a disproportionate allocation penalty.
