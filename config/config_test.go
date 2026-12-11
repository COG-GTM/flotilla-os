package config

import (
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

type listConfig struct {
	Config
	str   string
	slice []string
}

func (l listConfig) GetString(key string) string        { return l.str }
func (l listConfig) GetStringSlice(key string) []string { return l.slice }

func TestStringList(t *testing.T) {
	cases := []struct {
		name string
		conf listConfig
		want []string
	}{
		{"unset", listConfig{}, nil},
		{"env string", listConfig{str: "a,b"}, []string{"a", "b"}},
		{"env string with spaces", listConfig{str: "a, b,,c "}, []string{"a", "b", "c"}},
		{"yaml list entries kept intact", listConfig{slice: []string{"team sa", "a,b"}}, []string{"team sa", "a,b"}},
	}
	for _, tc := range cases {
		if got := StringList(tc.conf, "k"); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestStringListFromViper(t *testing.T) {
	t.Setenv("ALLOWED_SERVICE_ACCOUNTS", "team-a, team-b")
	confDir := "../conf"
	c, err := NewConfig(&confDir)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := StringList(c, "allowed_service_accounts"), []string{"team-a", "team-b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestStringListFromViperYAMLList(t *testing.T) {
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(strings.NewReader("k:\n  - team sa\n  - a,b\n")); err != nil {
		t.Fatal(err)
	}
	if got, want := StringList(&conf{v: v}, "k"), []string{"team sa", "a,b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
