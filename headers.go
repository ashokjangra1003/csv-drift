package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

func positions(s string) (map[string]int, error) {
	r := csv.NewReader(strings.NewReader(s))
	row, err := r.Read()
	if err != nil {
		return nil, err
	}
	if _, err := r.Read(); err != io.EOF {
		return nil, fmt.Errorf("provide one header row")
	}
	out := map[string]int{}
	for i, name := range row {
		name = strings.TrimSpace(name)
		if name == "" || out[name] > 0 {
			return nil, fmt.Errorf("blank or repeated column %q", name)
		}
		out[name] = i + 1
	}
	return out, nil
}

type Input struct {
	Old string `json:"old"`
	New string `json:"new"`
}

// Headers detects moved, missing and newly added columns before a scheduled CSV import.
func Headers(in Input) (map[string]string, error) {
	before, err := positions(in.Old)
	if err != nil {
		return nil, err
	}
	after, err := positions(in.New)
	if err != nil {
		return nil, err
	}
	diff := map[string]string{}
	for k, v := range before {
		if n, ok := after[k]; !ok {
			diff[k] = "missing"
		} else if n != v {
			diff[k] = fmt.Sprintf("moved %d to %d", v, n)
		}
	}
	for k := range after {
		if before[k] == 0 {
			diff[k] = "new"
		}
	}
	return diff, nil
}
