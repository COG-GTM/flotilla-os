package config

import (
	"reflect"
	"testing"
)

type sliceConfig struct {
	Config
	values []string
}

func (s sliceConfig) GetStringSlice(key string) []string { return s.values }

func TestStringList(t *testing.T) {
	cases := []struct {
		in   []string
		want []string
	}{
		{nil, nil},
		{[]string{""}, nil},
		{[]string{"a, b,,c"}, []string{"a", "b", "c"}},
		{[]string{"team sa", "other"}, []string{"team sa", "other"}},
		{[]string{"a,b", "c"}, []string{"a,b", "c"}},
	}
	for _, tc := range cases {
		if got := StringList(sliceConfig{values: tc.in}, "k"); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("StringList(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
