package main

import (
	"encoding/base64"
	"encoding/json"
)

func df251Type(int) string                { return "binary" }
func df251Floats(v *TypedValue) []float32 { return vqLittle(v.B) }
func df251JSON(v []float32) string {
	b, _ := json.Marshal(base64.StdEncoding.EncodeToString(df251Bytes(v, len(v))))
	return string(b)
}
