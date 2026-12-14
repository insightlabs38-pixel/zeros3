# MA3273: Price empty-session filtering after the compact run

MA3267 separately filters empty sessions at standalone mark
capture. Do not add its percentage to MA3268's compact run:
both remove some work tied to the old per-upload root layout.
If MA3267 stays exact under race, compare the same captured
rosters against the already clean compact run, with and
without filtering. Repeat dense and mostly-empty controls.

Keep the epoch mark capture and all Stats/LIST/expiry inventories
unchanged. Require complete exact root/observer and real
first-part transitions. If dense lock/heap work regresses, keep
the experiment or develop a bounded guard instead of selecting
a new default. This is not part of MA3271's two-patch portfolio.
