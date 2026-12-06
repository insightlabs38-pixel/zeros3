# Primary references

- [CloudTS, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-kai.pdf),
  §§3–4: separate metadata and data lifecycles to apply more suitable
  representations to each. Here the archive already exposes an exact
  metadata prefix; retain its identity and change only transport.
- [RASK, FAST 2026](https://www.usenix.org/system/files/fast26-zhao.pdf),
  §§2–3: larger logical groups reduce representation overhead but must
  retain exact index semantics. Coarse archive groups and per-record
  coding need independent accounting.
- [Cumulus, FAST 2009](https://www.usenix.org/legacy/events/fast09/tech/full_papers/vrable/vrable_html/index.html),
  §§3–4: a portable backup separates snapshot metadata and data and
  supports external compression. Whole-archive gzip is a real incumbent,
  so matching its byte price alone does not justify native complexity.
- [Apache Parquet format encodings](https://parquet.apache.org/docs/file-format/data-pages/encodings/):
  per-page encoding and dictionary scope inform the optional per-group
  trade-off. A ZeroS3 transport need not re-encode individual fields.
