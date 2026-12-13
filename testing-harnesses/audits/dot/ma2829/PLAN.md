# MA2829: keep an empty retirement commit from dirtying a clean locator

A carry can have no retirement ordinal to publish if its remaining
candidate list is empty or a concurrent republication canceled it.
Unconditionally calling `withoutPacks` installs an all-zero but nonnil
bitmap. Several consumers then take retired-state paths, and the clean
locator-generation writer refuses the state. Test a no-op publication
guard confined to the existing locked swap, without changing pin release,
logically gone rows, physical pack IDs, or actual retirement.

Reproduce both cases with a native clean packed store, verify exact
signed ranges and deep content, and test real retirement/old-reader
behavior normally and under race. The empty/cancel setup controls
reachability of the swap state; it is not a frequency estimate.

The older `retireSet.hide` path already returns its original snapshot
when it has no ordinal to mark. The online swap should keep the same
canonical clean-locator invariant without changing the retire set's
own `swapped` bookkeeping or the later unlink/old-reader gates.
