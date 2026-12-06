# LR110: price exact base-anchored payloads in portable thin archives

**A useful wire opportunity, not a format change.** Native changes-only
export already deduplicates exact chunks. For its remaining changed
payload, price the existing self-authenticating XD encoder against
only chunks in the exact declared base. Every chosen record was decoded
with the native frame parser and an independent copy/literal loop and
checked for byte and SHA-256 equality. Envelope, base digest and frame
tables are included in the price. No main engine output was changed.

| Pinned release pair | Native tree → modeled top-one | Native tar → modeled top-one |
|---|---:|---:|
| cmark 0.31.0 → 0.31.1 | 165,976 → 90,110 B | 277,968 → 81,087 B |
| LZ4 1.9.4 → 1.10.0 | 459,423 → 196,057 B | 414,408 → 170,541 B |
| jq 1.7.1 → 1.8.1 | 812,203 → 235,127 B | 958,874 → 129,798 B |
| Litestream 0.3.12 → 0.3.13, held out | 12,697 → 2,157 B | 91,925 → 3,108 B |

Tree lanes preserve unchanged manifests instead of manufacturing
updates. The projected total replaces only the native compressed
payload bytes, retaining all existing headers, records and metadata.
The lower-risk top-one sketch captured 99.4–100% of the broader priced
savings across all eight tree/tar cases. In jq tar it cut encoder
trials from 168 to 36 (679 → 83 ms of summed trial time), excluding
base feature acquisition and other export work. Gzip passthrough
barely benefited: 0–6.1% total across the four controls.

The cost is elsewhere: broader winners cite 3.6–6.5× as many bytes in
additional unique base chunks as thin-wire bytes they save on tree/tar
lanes. Restricting to bases already present in the exact reuse stream
retains little of the gain. This favors a local, available base over
remote relocation and is not a physical store-space result.
No network send was timed. Start MA173 as an explicitly gated,
base-only wire preview and verify the full native path.
