# MA3648: clean exact history-purge digest side selection
Current-owner transfer of the smaller-side idea seen in
MA3331. A singleton uses direct comparison, sparse groups
build membership for removed digests, dense groups keep the
old path. No change to precise retirement, shared/current
roots, sentinel, replay, journals or persistence.

Seven ordinary and six runtime race groups, both Linux
builds, exact current producer and forward/inverse. Exact
singleton/duplicate/current/sentinel control plus real
precise purge, shared snapshot roots and replay. MA3636
prices isolated digest filtering; it does not imply a
whole-prune wall or retained-storage change on its own.
