package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

func TestMA336SelectedDecodeParity(t *testing.T) {
	for _, n := range []int{0, 128, 256, 4096, 16384, 32768} {
		for _, indent := range []bool{false, true} {
			base := lr182Object(n, indent)
			for _, suffix := range []string{"}", ",\"chunks\":[]}", ",\"chunks\":null}", ",\"chunks\":5}", ",\"chunks\":[{\"length\":false}]}", ",\"chunks\":[{\"length\":23}]}", ",\"chunks\":[null]}", ",\"chunks\":\"invalid\"}"} {
				raw := append(bytes.Clone(base[:len(base)-1]), suffix...)
				var want syncObjectDescriptor
				expectedError := json.Unmarshal(raw, &want)
				got, err := decodeSyncDescriptor336(raw)
				if fmt.Sprint(err) != fmt.Sprint(expectedError) || !reflect.DeepEqual(want, got) {
					t.Fatal(n, indent, suffix, err, expectedError, len(want.Chunks), len(got.Chunks))
				}
			}
		}
	}
}
