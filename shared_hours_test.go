package main

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestSharedHours(t *testing.T) {
	cases := []struct{ name, input, expected string }{
		{"Bangkok and Berlin in winter", `{"date":"2026-01-12","teams":[{"zone":"Asia/Bangkok","start":9,"end":17},{"zone":"Europe/Berlin","start":9,"end":17}]}`, `["08:00Z","09:00Z"]`},
		{"Berlin summer time", `{"date":"2026-07-06","teams":[{"zone":"Europe/Berlin","start":9,"end":10}]}`, `["07:00Z"]`},
		{"unknown zone", `{"date":"2026-07-06","teams":[{"zone":"Nowhere","start":1,"end":2}]}`, ""},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			err := run(strings.NewReader(test.input), &out)
			if test.expected == "" {
				if err == nil || out.Len() != 0 {
					t.Fatalf("expected rejection, got %q and %v", out.String(), err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var got, want any
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(test.expected), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %s, want %s", out.String(), test.expected)
			}
		})
	}
}

func TestInputBoundary(t *testing.T) {
	for _, bad := range []string{"{", "null", "[]", `{"unexpected":true}`, "{} {}"} {
		if err := run(strings.NewReader(bad), &bytes.Buffer{}); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
