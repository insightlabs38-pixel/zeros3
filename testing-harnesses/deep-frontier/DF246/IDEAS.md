# DF246: ideas beyond the mission

- Views (16zx2, DF205) with collections as members: a read session over rows, files and objects of one cut, held for its time.
- Conditions by ranges for file trees, as collections have them: a directory that did not change since a generation, for builds that read it.
- A head that many clients condition on starves them (raw/lab.jsonl, "contended"): a queue that hands the collection's lock on in turn to conditions, too.
