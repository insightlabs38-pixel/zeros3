# MA3126 · Qualify typed native describe dispatch on DF95/96 close

The previous typed-dispatch idea was remeasured against the actual
DF94 native handler in MA3117. Make its narrow current-owner patch:
call the descriptor implementation with already typed batch fields;
parse the real v1 query once, including both existing closure flags.
Keep native JSON, allocation budgets, authentication, and errors the
same. Do not change the envelope writer or archived lookup itself.

Compare signed native and v1 replies byte-for-byte with a compiled
oracle from the exact owner, including missing and archived keys,
bounded native controls, and authority transfer. Run normal/race,
both Linux builds and zero-fuzz reapplication.
