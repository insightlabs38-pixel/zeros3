# Held-out set, written before its data was fetched and with the engine of the commit that adds this file

`fetch.py` of DF187, packages werkzeug:sdist:9 sphinx:sdist:5 networkx:sdist:5 pandas:wheel:2, all in one bucket, a prefix each, beside a
neighbour's bucket of 2000 objects that three clients read and write. `online.py`, three rounds, owners werkzeug, sphinx and pandas. Each owner is
deleted with all versions; "collected": gc and repack have run, "deleted": not yet. The pin's engine does the arms with the server stopped and
the one with a second store. Development set: click, flask.

Expected (medians):
1. The scope has the same state_sha256 as before the loss in every arm but the second store's, whose versions are lost; `verify -deep` passes.
2. While the owner comes back no request of the neighbour fails, and its longest time without a read or a write stays under 60 ms
   (with nothing going on: 5 to 15 ms). With the server stopped it is at least the import's time, over 100 ms for every owner.
3. The restore itself takes at most 1.3 times as long as stop, import and start with the gzip archive; with lzma not more.
4. Sent: at most 1.05 times the scope's content when it was collected, and under 1% of it when it was only deleted.
5. The server needs less than 150 MB more memory at its peak than with nothing going on.
