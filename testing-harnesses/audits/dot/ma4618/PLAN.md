# MA4618: qualify sorted live/released registry validation
Carry the simple monotonic intersection from MA4592, without an
adaptive threshold. Check all live fields and ordering before handling
releases; preserve the exact active/released overlap refusal, chain
rules and seal encoding. No capacity guard or mutation fanout change
is included. Pass the existing registry, crash, release and backup
controls under ordinary/race with both builds and exact inverse.
