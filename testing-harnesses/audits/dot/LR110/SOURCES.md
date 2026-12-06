# Primary literature and source releases

- [Cross-Backup First, 2026](https://www.mdpi.com/2079-9292/15/20/4712),
  §§3–5: prioritizes base candidates from earlier backups. In this
  portable format the candidate universe is stricter: the single exact
  declared base. Test same-key locality and stable sketches independently.
- [LoopDelta, ACM TOS 2025](https://ranger.uta.edu/~jiang/publication/Journals/2025/ACM-ToS%28LoopDelta%29.pdf),
  §§3–4: separates base selection from extra restore I/O and uses cache
  availability in policy. Our additional unique base bytes are an actual
  logical inventory count, not yet measured device I/O.
- [SkySync, FAST 2026](https://www.usenix.org/system/files/fast26-zhang-zhihao.pdf),
  §§3–4: reuses storage-maintained fingerprints for delta generation.
  Native verified bundle manifests and content hashes supply identities;
  approximate similarity is only a candidate selector.
- Upstream release input: [cmark](https://github.com/commonmark/cmark/releases),
  [LZ4](https://github.com/lz4/lz4/releases),
  [jq](https://github.com/jqlang/jq/releases), and
  [Litestream](https://github.com/benbjohnson/litestream/releases).
  Exact codeload URLs are in code/download.sh and bytes are pinned by hash.
