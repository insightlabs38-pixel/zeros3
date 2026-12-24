# F52 ideas beyond scope

1. **Declared cuts for containers without a page chain.** HDF5/NetCDF4 chunks and Zarr v3 shard inner chunks are known
   only from an index (B-tree, shard index at the end). A catalog the client already has (a kerchunk reference file)
   could be passed with a PUT or compose as a list of cut positions: cuts never change bytes, so an untrusted list is safe
   within the existing budget. Measured motivation: a Zarr projection of a 141 MB HDF5 file stores 62.5 MB more on both
   builds (raw/e5). Needs a request field or a re-cut maintenance step; compare against keeping the catalog only.
2. **Footer-guided re-cut for non-dictionary column chunks.** The footer gives exact column-chunk starts; a maintenance
   pass could re-cut the few chunks around starts the stream walk missed (DuckDB: 5.7% new on projections). Rewrite cost
   is about two chunks per start; worth it only for stores that make projections or rewrites often.
