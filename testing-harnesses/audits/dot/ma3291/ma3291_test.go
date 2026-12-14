package main

import "testing"

func TestMA3291ExactDiagnostics(t *testing.T) {
	ma3291Direct.Store(true)
	defer ma3291Direct.Store(false)
	t.Run("flat and invalid", TestMA3276FlatProofsStillValidate)
	t.Run("existing deeper bodies", TestDF97BodiesSharedFramesEqualIncumbent)
}
