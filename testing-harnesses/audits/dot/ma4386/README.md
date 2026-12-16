# MA4386: native reuse digest-owner accounting
One clean candidate on frozen DF117/118. Independent accounting and real signed
cold/all-present sessions matched in ordinary and race runs. The isolated
duplicate accounting control allocated 241,056 vs 120,528 bytes. Both arms
allocated zero for the empty missing set in this isolated control. This is not a
whole-session allocation or speed claim. Two Linux builds and exact inverse pass;
no transfer, wire, data or format change.
