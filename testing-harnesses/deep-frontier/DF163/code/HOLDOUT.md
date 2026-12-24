# Held-out plan, written before its inputs were fetched

Development data: Django 5.0, 5.1, 5.2 sdists (raw/dev.jsonl) and the Go 1.27.5 source as one tar (raw/reuse.txt). The engine is frozen for this; defects may
be fixed and are then reported.

Inputs (PyPI): **text** scikit-learn sdists 1.5.2, 1.6.0, 1.6.1; **binary** grpcio cp312 manylinux x86_64 wheels 1.66.0, 1.67.0, 1.68.0, unpacked.
Run: code/run.sh, three rounds with the arms in another order each, every arm on its own copy of the store; round trips of 0 and of 20 ms (a relay
on loopback delays both directions). Results are compared by SHA-256 in every run.

Compose arms: *shard* (every file of the last release as one tar): download, tar and PUT; compose from a listing. *edit* (100 KB inserted and 3 MB
dropped in the last release's tar): download and PUT; S3 multipart with UploadPartCopy; `sync` by a client that has the edited file; compose. *tree to
tar*: online export and PUT; compose. Transfer arms (tree and ext4 volume; the destination empty, one release behind, or holding the files as objects):
transfer; transfer with compression for 100 Mbit/s; bundle exported online and imported into the stopped destination.

Expected:
1. compose sends under 20% of the download's bytes for a shard and under 1% for the other two; stores no more than the PUT of the same bytes; takes no
   longer than any arm at 0 ms and less than half of the download at 20 ms.
2. for the edit, a client that has the file already is not beaten on bytes by more than the descriptors it sends.
3. transfer to a server with the objects sends under 15% of the tree's bytes; one release behind, no more bytes than are new.
4. the bundle is smaller than the uncompressed transfer wherever the destination has nothing of the content: that is its use.
