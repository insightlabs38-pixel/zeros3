# MA1147: serving-only root portfolio, with unchanged producer keys

**Qualified one standalone patch** on closed DF67/68 `12935983542a73d42cc53c696f36db25150b46e1`. Combines MA1132 scoped dense pricing and live-incarnation FIFO, MA1140 sparse promotion after the existing verified serving open, and MA1145 sized root reads. Do not stack this on those patches or MA1137. It does not include the fused parser held in MA1146.

- **Preserves both pricing and identity**: the 128-ref cache charge remains 8,804 B and the live-replacement cohort yields four roots at 37,008 B under 37,200 B. Promoting dense offsets only swaps the live cache pointer; stale-reader guard passed. All producer keys unchanged; no format/cache-version change.
- **Ordinary and race**: 224 exact signed ranges plus 9 whole responses each across combined checks, no fallback, deep Verify, exact bounded-reader behavior and strict producer source verification. Retained array bytes for 48/128/640 refs are 392/32/160. Standalone unified diff reapplies with zero fuzz and byte-for-byte source equality.
- **Choice**: retain this as the integration-ready **serving-only** alternative with the original scope/guard, not as a declaration of deployment or a replacement for the broader experimental MA1137 path. The individual components have separate experiment receipts; no combined throughput, memory RSS or cold-disk claim.
