# Held-out plan, fixed before the data was fetched (2026-12-26)

One application of three parts on one server, from one release to the next and back. No package named here was used in development, nor by DF204-DF206.

| part | first state | next state |
|---|---|---|
| `site`, a file tree | wheel of plotly 5.23.0, unpacked | 5.24.0 |
| `disk`, a volume | 256 MiB ext4 image with the wheel of notebook 7.3.0 (`mke2fs -d`) | 7.4.0, a new image |
| `docs`, objects below a prefix | sdist of jupyter-server 2.14.0, unpacked | 2.15.0 |

Each part has a file `RELEASE` with the state's number, in the disk at a fixed offset beyond the file system. If a version does not exist, the next
higher one of the same minor release is taken. zeros3 is the integrated engine; loopback, one host.

**Arms.** `sequential`: what a client can do on the pin with the same content: objects by PUT and DELETE, the tree by `tree sync`, the image by
`image capture`, which writes its changed blocks as one generation; and back the same way from the first state's files, but the disk by `compose` from its old generation, which needs no content. `group`: stage, commit; back by `capture revert`.
Three rounds each, alternating, each on a new store that holds the first state.

**Measured.** (1) A reader that asks for the three RELEASE marks in a loop: how many looks show parts of two states, and for how long that is possible.
(2) Time from the first visible change to the last; time of the commit call. (3) Bytes sent. (4) Bytes in the store before, while staged, after the commit, after going back,
and after that with the staged rest gone. (5) Time and changed bytes of `capture diff`. (6) An archive of the state after going back, restored without the store: equal to the first state, by path and SHA-256;
the retained next state too.

**Expected.**
1. sequential: mixed looks in every round; group: none in any.
2. The commit call takes less than 100 ms; `capture revert` less than 250 ms with the capture before it.
3. Going back sends no content and adds less than 1 MB to the store; the sequential way back sends what differs again.
4. `group` takes no longer than 1.5 times `sequential` from the start to the end, staging included.
5. A diff takes less than 0.2 s.
