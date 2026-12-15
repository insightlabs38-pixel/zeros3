# MA3342: wake repair with two live deadlines

The exact [MA3337 patch](../ma3337/README.md) passed this
additional holdout, with no second patch. An actual young
staging file and eight loose objects stayed on disk and
the object bytes stayed exact through both pre-deadline
passes. In one case the loose cohort was due first; in
the other, the staging file was due first. The pass
reported both deadlines and saved the earlier deadline
in the idle snapshot in both controls.

Both orderings passed ordinary and race with the existing
remote-staging sweep control. This tests preservation of
the earlier deadline, not observed background wake latency.
