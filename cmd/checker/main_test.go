package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		stdin          string
		stdout, stderr string
		code           int
	}{
		{"sans argument", nil, "", "", "", 0},
		{"OK du sujet", []string{"3 2 1 0"}, "rra\npb\nsa\nrra\npa\n", "OK\n", "", 0},
		{"KO du sujet", []string{"3 2 1 0"}, "sa\nrra\npb\n", "KO\n", "", 0},
		{"triée mais b non vide", []string{"1 2 3"}, "pb\n", "KO\n", "", 0},
		{"aucune instruction", []string{"1 2 3"}, "", "OK\n", "", 0},
		{"pas un entier", []string{"3 2 one 0"}, "rra\npb\nsa\n\n", "", "Error\n", 1},
		{"doublon", []string{"1 1"}, "", "", "Error\n", 1},
		{"instruction inconnue", []string{"2 1"}, "swap\n", "", "Error\n", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, strings.NewReader(tt.stdin), &stdout, &stderr)
			if stdout.String() != tt.stdout || stderr.String() != tt.stderr || code != tt.code {
				t.Errorf("stdout=%q stderr=%q code=%d", stdout.String(), stderr.String(), code)
			}
		})
	}
}
