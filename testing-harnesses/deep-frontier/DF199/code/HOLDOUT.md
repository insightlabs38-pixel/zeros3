# Held-out set, written before its data was fetched and with the engine of the commit that adds this file

`fetch.py` of DF187: ansible-core:sdist:1 (many small text files) and pyarrow:wheel:1 (few files, large machine code). Each is synchronized into a bucket of the
pin's engine as one object per file, and as one ext4 image of the same files. `into.py`, three rounds, arms in random order, every arm on its own copy of the
store. Development set: django:sdist:1, numpy:wheel:1.

- **tree**: the prefix as a new tree of the same server. `compose` against the ways the pin has: a directory exported by snapshot, imported into a store of the client and transferred
  (online), or imported with the server stopped.
- **volume**: the image object as a new volume. `compose` against a download written through the volume API (online), and `volume import-object` with the server stopped.

Expected (medians):
1. Every result, read by the pin's engine, has the source's bytes, and `verify` passes.
2. `compose` moves under 50 KB for either set; the online ways of the pin at least the content (tree) or the allocated part of the image (volume).
3. It takes less than half of the time of the fastest online way, and no longer than the offline way, which also stops the server.
4. The store grows by no more than with the pin's import of the same files or image (Django, development: 7% of the content, files of up to 2 KiB kept in the map).
