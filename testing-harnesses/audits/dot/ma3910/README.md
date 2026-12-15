# MA3910: precompute reconstruction window bounds, reuse bounded scratch
Calculate the original window bounds from one immutable locator view
and reuse one transient map across serial probe counts. Drop that map
rather than retain it when more than 2,048 windows were used in a
probe. No persistent memo, rank change, layout selection change,
prefetch or stored format change.

Exact independent stock reference on actual native packed families,
duplicated/missing probes and full/partial/empty planned coverage.
Existing real B5 relayout still verifies exact data and pack order
ordinary and race. Producer stamp, both Linux builds, and exact
patch inverse passed.

Independent MA3892 measured 4,160 repeated actual-family probes:
3.84→1.73 ms and 2.126 MB→8.5 KB allocated at 33 planned pieces.
This is isolated planner expense, not whole maintenance time. The
patch is independently stamped; don't stack it onto another stamp.
