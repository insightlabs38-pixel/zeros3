package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
)

func (c *DeriveRecipe) stockID5064() string {
	type in struct {
		Name, Kind, Path string
	}
	type step struct {
		Input, Op        string
		Version          int
		Include, Exclude []string
		To               string
		Strip            int
	}
	v := struct {
		Format string
		Inputs []in
		Steps  []step
	}{Format: deriveFormat}
	for _, x := range c.Inputs {
		k, p := "tree", x.Path
		if x.Bucket != "" {
			k, p = "objects", x.Prefix
		}
		v.Inputs = append(v.Inputs, in{strings.ToLower(x.Name), k, p})
	}
	for _, s := range c.Steps {
		v.Steps = append(v.Steps, step{strings.ToLower(s.Input), s.Op, deriveOps[s.Op], s.Include, s.Exclude, s.To, s.Strip})
	}
	b, _ := json.Marshal(v)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}
