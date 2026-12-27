package main

import (
	"strings"
)

func (s *Store) stockExpCheckPart2126(x *ExperimentRecord, p *ExperimentPart, verify bool) (meta, data, problem string) {
	rd, err := s.FileTreeOpenReader(p.Tree, p.Generation)
	if err != nil {
		return "missing", "missing", err.Error()
	}
	defer rd.Close()
	files, _, err := ckTreeFiles(rd)
	if err != nil {
		return "damaged", "damaged", err.Error()
	}
	role := x.role(p.Member)
	if !verify {
		switch p.Role {
		case "checkpoint":
			c, err := ckFilesReader(files)
			if err != nil {
				return "damaged", "unverified", err.Error()
			}
			if st := c.Status(); !st.Complete {
				return "damaged", "unverified", strings.Join(st.Problems, "; ")
			}
		case "corpus":
			if _, err := expShards(files, role); err != nil {
				return "damaged", "unverified", err.Error()
			}
		}
		return "present", "unverified", ""
	}
	d, err := expDerive(files, role, func() (*CheckpointReader, error) { return ckFilesReader(files) })
	if err == nil && p.Role == "array" {
		err = s.expElements(&d.part, p.Tree, p.Generation)
	}
	if err == nil {
		err = s.expCorpusPlan(&d.part, p.Tree, p.Generation, true)
	}
	if err != nil {
		return "damaged", "damaged", err.Error()
	}
	return expCompare(p, &d.part)
}
