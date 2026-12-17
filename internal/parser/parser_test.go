package parser

import (
	"reflect"
	"strings"
	"testing"

	"push-swap/internal/stack"
)

func TestIntegers(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    []int
		wantErr bool
	}{
		{"aucun argument", nil, []int{}, false},
		{"argument vide", []string{""}, []int{}, false},
		{"un seul argument", []string{"2 1 3"}, []int{2, 1, 3}, false},
		{"plusieurs arguments", []string{"2", "1 3"}, []int{2, 1, 3}, false},
		{"nombres négatifs", []string{"-2 0 5"}, []int{-2, 0, 5}, false},
		{"mot", []string{"0 one 2 3"}, nil, true},
		{"nombre décimal", []string{"1 2.5"}, nil, true},
		{"trop grand", []string{"1 99999999999999999999"}, nil, true},
		{"doublon", []string{"48213 48209 48215 48209 48212"}, nil, true},
		{"doublon écrit autrement", []string{"7 007"}, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Integers(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, erreur attendue : %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("obtenu %v, attendu %v", got, tt.want)
			}
		})
	}
}

func TestInstructions(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []stack.Op
		wantErr bool
	}{
		{"vide", "", nil, false},
		{"valides", "sa\nrra\npb\n", []stack.Op{stack.SA, stack.RRA, stack.PB}, false},
		{"ligne vide finale", "sa\n\n", []stack.Op{stack.SA}, false},
		{"ligne vide au milieu", "sa\n\npb\n", nil, true},
		{"inconnue", "sa\nxx\n", nil, true},
		{"majuscules", "SA\n", nil, true},
		{"espace en trop", "sa \n", nil, true},
		{"deux sur une ligne", "sa pb\n", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Instructions(strings.NewReader(tt.input))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, erreur attendue : %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("obtenu %v, attendu %v", got, tt.want)
			}
		})
	}
}
