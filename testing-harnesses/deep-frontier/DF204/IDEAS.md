# Beyond DF204
- A live session as a participant: freeze its layer as a capture does, and let the frozen generation be the staged one, so that a running guest's disk and a description change together without a fork.
- Commitments of the new generations inside an object of the same request (a placeholder that the server fills in before it stores the object).
- Waiting reads: "answer when this tree has passed generation N", so that followers of a pointer need not poll.
