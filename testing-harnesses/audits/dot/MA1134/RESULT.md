# MA1134: sparse exact virtual-component offset tables

On pinned DF67/68 the store-backed virtual component can seek from an exact sparse cumulative checkpoint rather than retaining an int64 start for every ref. This is distinct from earlier SST block indexing. Both variants share an incremental prefetch traversal, so the comparison isolates dense-versus-sparse initial seek, not word-for-word bare upstream. No persistent representation or physical chunk identity changes.

| Layout, 2,048 irregular refs | Offset-array capacity |
|---|---:|
| Dense | 16,392 B |
| Every 8 refs | 2,048 B |
| Every 16 refs | 1,024 B |
| Every 32 refs | 512 B |

Normal and race verified all 4,096 start/end boundaries per mode, 49 extra native source reads per mode including a partial EOF, and 3,840 paired 4 KiB reads per mode matrix. A repeated verified backing chunk also exercised an exact read crossing 4 GiB of a 4,362,076,160-byte virtual descriptor without allocating a 4 GiB file; that large case is a local source-range fixture, not an authored signed object. 

Signed service speed is not claimed. Native paired per-read allocations were unchanged; CPU varied across rounds even for dense duplicate controls. The memory effect here is on the offset table, not all descriptor memory, store size, or RSS. Keep the stride-32 option for the actual signed follow-up [MA1135](../MA1135/PLAN.md); do not stack unmodified with a root price that assumes a dense offsets slice.
