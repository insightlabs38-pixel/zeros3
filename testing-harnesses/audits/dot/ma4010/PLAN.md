# MA4010: qualify typed projection replay without test switches

Port only MA3994's typed decoder substitutions to pristine
DF110/111, one producer stamp. Verify actual durable JSON,
compact PUT v1, compact PUT/DELETE v2, and grouped J2 frames.
The same expected scopes must succeed in process and after
reopen; stale cursors still fail and existing signed projection
must pass. No frame parser fork or protocol change. Require
ordinary, race, both Linux builds and exact forward/inverse.
