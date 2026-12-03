# F17 holdout freeze

Written 2026-12-03T23:44Z, before any holdout input was fetched or opened, and before any F17 result existed.

## Selection (code/fetch_f17.py, split `holdout`)
No package below was fetched by F15 or F16 (checked against their fetch scripts).
- **H17-npm** (collection, one object per file): lit 3.2.1, preact 10.25.4, chart.js 4.4.7, d3 7.9.0, graphql 16.10.0,
  ajv 8.17.1, pino 9.6.0, fastify 5.2.0, mongoose 8.9.3, svelte 5.16.0.
- **H17-json** (collection): cldr-dates-full 45.0.0, every .json member.
- **H17-bin** (collection): the .so members of the cp312 manylinux x86_64 wheels of psutil 6.1.1, bcrypt 4.2.1,
  lz4 4.3.3, xxhash 3.5.0, mmh3 5.0.1, ruamel.yaml.clib 0.2.12, kiwisolver 1.4.8, brotli 1.1.0.
- **H17-mix**: the union of H17-npm, H17-json and H17-bin in one store (keys keep their family prefix).
- **H17-ver** (one key, 6 versions, lifetime track): lodash 4.17.10, 4.17.11, 4.17.15, 4.17.19, 4.17.20, 4.17.21,
  member package/lodash.js.

Wire files are checked against the registry digests; every object's SHA-256 is written to manifest-holdout.tsv at
fetch time and copied into raw/ with the confirmation receipts.

## Acceptance
Rules for each track are appended below, with a timestamp, before the holdout fetch. Results are reported
whatever they are; a deviation (missing package, fetch failure, rule change) is recorded here before measurement.
