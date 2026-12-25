# Held-out set, written before its data was fetched and with the engine of the commit that adds this file

`fetch.py` packages jinja2:sdist:9 pygments:sdist:6 django:sdist:5 cryptography:wheel:6 numpy:wheel:3, all in one bucket, a prefix
each; `scope.py`, three rounds, owners jinja2, django and cryptography. Development set: click, flask, requests, markupsafe.

Expected (medians):
1. Every version and object of an owner is equal in IDs, times, reasons and bytes after the import, the first and the next.
2. Moved: the lzma archive of a source owner is under a third of its content; under 5% of the whole store for jinja2.
   For wheels (compressed already) 0.95 to 1.02 of the content.
3. Against copying the store and carving the owner out, the only other way that is exact: less space in between, at least 10 times
   less for jinja2; slower with lzma, within 2 times with gzip.
4. A plan takes under 0.1 s for each owner and reads no content.
5. The next release on the first archive as base: under a quarter of the first archive for source owners.
6. The new store is not larger than what a client's replay gives.
