package utils

import "testing"

func TestAny(t *testing.T) {
	tests := []struct {
		name  string
		bools []bool
		want  bool
	}{
		{
			name:  "any",
			bools: []bool{false, true, false},
			want:  true,
		},
		{
			name:  "!any",
			bools: []bool{false, false, false},
			want:  false,
		},
		{
			name:  "empty",
			bools: []bool{},
			want:  false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := Any(test.bools...)
			if got != test.want {
				t.Errorf("Any() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestAll(t *testing.T) {
	tests := []struct {
		name  string
		bools []bool
		want  bool
	}{
		{
			name:  "all",
			bools: []bool{true, true, true},
			want:  true,
		},
		{
			name:  "!all",
			bools: []bool{false, false, false},
			want:  false,
		},
		{
			name:  "empty",
			bools: []bool{},
			want:  false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := All(test.bools...)
			if got != test.want {
				t.Errorf("Any() = %v, want %v", got, test.want)
			}
		})
	}
}
