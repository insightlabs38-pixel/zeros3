# MA3239: Detached multipart roster with a bounded mutation overlay

Check whether the large native churn gains survive without retaining
whole multipartUpload objects. Use the detached compact base, frozen
time strings and a 32-entry identity-only delta; allow one capture,
publish only against the same membership revision, and reject cap
overflow. Keep room for copied delta strings within the base budget.
Prove exact flat pages, including a forced post-capture update and
same-key markers, against the owner Store method on real release
name histories. This is not mutation-hook or signed-route wiring.
