# Beyond this mission

- Open the staged copy once: let the check before the commit become the writer. It would halve the write pause of stores with many keys, but the
  owner's open writes, so it needs an open that defers all writes until the commit.
- NBD clients and mounts hold one store. A front for them like the one for HTTP would let a move keep them.
