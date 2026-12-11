# MA1224: qualify compact immutable index metadata without charging changes

Store validated wire and dense integer starts, reconstruct the row
view on demand, preserve sorted-lookup/parse semantics and exact
stash layout. Leave LRU accounting and cap behavior unchanged. Update
the existing index parser assertions to use logical row access rather
than a specific backing slice. Gate signed mixed/raw/DEFLATE/LZRC,
existing parser/trailer/read paths, race, source identity and both
Linux builds. A fuller charge is a different policy candidate.
