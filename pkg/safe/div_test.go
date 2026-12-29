package safe

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiv(t *testing.T) {
	tests := []struct {
		name        string
		numerator   float64
		denumerator float64
		want        float64
		wantErr     error
	}{
		{name: "TestDiv_fraction", numerator: 10, denumerator: 4, want: 2.5, wantErr: nil},
		{name: "TestDiv_zeroNumerator", numerator: 0, denumerator: 5, want: 0, wantErr: nil},
		{name: "TestDiv_negative", numerator: -9, denumerator: 3, want: -3, wantErr: nil},
		{name: "TestDiv_zeroDenumerator", numerator: 10, denumerator: 0, want: 0, wantErr: ZeroDeviesion},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Div(test.numerator, test.denumerator)
			if test.wantErr != nil {
				assert.ErrorIs(t, err, test.wantErr)
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, test.want, got)
		})
	}
}
