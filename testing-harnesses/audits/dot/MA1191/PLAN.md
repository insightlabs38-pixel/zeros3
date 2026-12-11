# MA1191: clean grouped binary offload observer

Qualify standalone on DF69/70 and as an additional patch after MA1184.
The exact legacy observer stays available to all existing consumers.
Borrow the validated per-root digest roster only within a synchronous
offload callback; never retain it or change mark validation/order.
Use the native MA1185 corpus scopes and inherited DF22 offload/recall
proof in normal and race with identical plans/requests and producer
keys. No effect on on-disk format or actual transfer codec.
