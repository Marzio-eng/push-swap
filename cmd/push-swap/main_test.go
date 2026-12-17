package main

import (
	"bytes"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		stdout, stderr string
		code           int
	}{
		{"sans argument", nil, "", "", 0},
		{"déjà triée", []string{"0 1 2"}, "", "", 0},
		{"deux éléments", []string{"2 1"}, "sa\n", "", 0},
		{"pas un entier", []string{"0 one 2 3"}, "", "Error\n", 1},
		{"doublon", []string{"48213 48209 48215 48209 48212"}, "", "Error\n", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tt.args, &stdout, &stderr)
			if stdout.String() != tt.stdout || stderr.String() != tt.stderr || code != tt.code {
				t.Errorf("stdout=%q stderr=%q code=%d", stdout.String(), stderr.String(), code)
			}
		})
	}
}
