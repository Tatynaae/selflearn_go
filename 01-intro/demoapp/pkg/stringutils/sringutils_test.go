package stringutils_test

import (
	"testing"

	"demoapp/pkg/stringutils"
)

func TestRev(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{
			name: "test 1",
			s:    "ABC",
			want: "CBA",
		},
		{
			name: "test 2",
			s:    "12345",
			want: "54321",
		},
		{
			name: "test 3",
			s:    "АБВ",
			want: "ВБА",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stringutils.Rev(tt.s)
			if got != tt.want {
				t.Errorf("Rev() = %v, want %v", got, tt.want)
			}
		})
	}
}
