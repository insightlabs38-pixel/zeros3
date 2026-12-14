# MA2858 — Filter hot directory inventory before sorting and reserving

On 4,096 real V2 packs, compare the exact typed inventory after disregarding
0, 4,096 or 16,384 unrelated directory entries. Each arm retained original
physical tier, name, sorted order and path, including correct handling of
pack-shaped directory names and an absent hot directory.

Combined filter-before-sort and exact reservation lowered directory scan
CPU 10.8%, 12.9%, and 10.5%, and allocation 24.5%, 18.8%, and 10.3%.
CPU improved 19/21 pairs total; allocation improved every pair. Filtering
alone lost on clean inventory and reservation alone lost on every
median CPU, so retain attribution and the combined experimental code.
Not a full startup claim. A clean follow-up needs tiny-directory controls,
read errors and physical signed replay; warm/cold path is unchanged.
