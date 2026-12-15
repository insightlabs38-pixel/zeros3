# MA3874: close the already-passed remote replay scope without repeating it
The clean MRU candidate passed all three ordinary/race native replay
checks. The focus selector repeated the Test prefix for producer
validation and therefore did not select it. Preserve both exact
completed replay receipts, independently run the missing producer
validation, both Linux builds and patch inverse. No source or gate
relaxation. This is separate from remote prefetch policy.
