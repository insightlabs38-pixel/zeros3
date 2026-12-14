# LR883 sources

- [Two-level massive string dictionaries, Information Systems 128](https://www.iris.sssup.it/retrieve/edebb23f-7d04-4229-ac6f-65f9c7a0b8fc/Two-level%20massive%20string%20dictionaries.pdf), §§2–4: separate block storage from first-key indexing. This study uses simple restart anchors, not a Patricia trie, and keeps the full roster in memory.
- [Random Access in Grammar-Compressed Strings, ICALP 2026](https://drops.dagstuhl.de/storage/00lipics/lipics-vol374-icalp2026/html/LIPIcs.ICALP.2026.86/LIPIcs.ICALP.2026.86.html), introduction and results: random access trades off space and bounded decode work. ZeroS3 has short exact page cursors, so compare actual restarted decoding before adding any compressed representation.
