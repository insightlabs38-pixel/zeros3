# MA4806: reuse preparation records, not channels

Current clean ring bounds the pointer index but one fresh restore
record is still allocated per entry. Test replacing just that object
with a record owned by the existing bounded window. Retire a slot
only after ready and synchronous commit/rewitness; clear every
pointer field even in the final window. Never reuse closed channels.
Both arms use identical ring scheduling; generator begins at
pristine DF123/124 and stages the two changes together without
stacked stamps if selected later.

Live DF89 fixtures include true signed restore, conflict, deletion,
legacy/paged snapshots, width 1/8/64 and exact metadata/history/order.
The isolated creation loop prices only record/channels, not actual
operation time or retained RSS. Keep off by default in this trial.
