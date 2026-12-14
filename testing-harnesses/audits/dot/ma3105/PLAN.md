# MA3105 · Avoid canceling unchanged history roots one by one

A graph mark compares two immutable namespace views. An append to a
retained history can share the earlier slice prefix. Measure an
exact same-backing-pointer shortcut, and a second arm that compares
entry identities when a slice grows onto a new array. Preserve
GraphRoots, CRC/content verification, net roots, UUID counts and
existing per-object behavior. Exclude the representation-root path:
its resolution may consult even apparent no-op UUID entries.

Cover real append, overwrite, prune, history reallocation and multiple
epochs, each checked against the independent full graph walk. Keep
authority/representation controls selected, and treat an unchanged
GraphRoots counter as compatibility, not proof of avoided disk reads.
