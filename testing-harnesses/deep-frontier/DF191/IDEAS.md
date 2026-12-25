# Ideas beyond DF191

- **A whole server's scope at one moment.** The keys of a restored scope appear in groups. A transaction (DF188) makes many keys appear at once, but writes each key once; a chain of versions for one key in its
  record would let a history of any size be one all-or-none change, also over a crash, at the price of its store feature.
- **Reading from an archive before it is imported.** The open files already answer as a server. The destination could publish a history at once and fetch content that a client asks for first, as a mount of a bundle does.
  Then an object is there in milliseconds whatever the size of the scope; until the end the archive is a part of the store, which needs a durable record of that.
- **Protection domains as a source.** `protect restore` rebuilds a whole store. Its opened generation could be served in the same way, so that one bucket of a lost store comes back into another server.
