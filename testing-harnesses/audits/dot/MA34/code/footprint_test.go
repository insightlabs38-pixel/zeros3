package main

import (
	"reflect"
	"testing"
)

func TestMA34Footprint(t *testing.T) {
	for _, v := range []struct {
		name string
		x    any
	}{{"window", repIRwindow{}}, {"predictor-model", repIRpredModel{}}, {"escape-model", repIRe2model{}}} {
		t.Logf("MA34RESIDENT model=%s structBytes=%d", v.name, reflect.TypeOf(v.x).Size())
	}
}
