# Beyond DF169

- **Namespace pages are now the largest resident part** of a store of small objects: about 80 bytes a key (raw/costmap.txt), all pages decoded to stay after an open. A bound with
  eviction, as the records now have, belongs to the namespace's owners.
- **Header-only proof of format 2 records.** A record header holds 8 digest bytes. With 16 bits more, or a digest check in the record, a lost index entry of a compressed record could be restored
  without the pack's protection set. That is a pack format change and needs a reason of its own.
