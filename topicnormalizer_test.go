package topicnormalizer_test

import (
	"slices"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	tn "github.com/jeffersongoncalves/laravel-go-topic-normalizer"
)

func TestSlugsLikeLaravel(t *testing.T) {
	cases := map[string]string{
		"  Laravel Framework ": "laravel-framework",
		"São Paulo":            "sao-paulo",
		"snake_case":           "snake-case",
		"vue.js":               "vuejs",
		"me@home":              "me-at-home",
		"--a  --  b--":         "a-b",
		"!!!":                  "",
	}
	for in, want := range cases {
		if got := tn.Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDedupesFiltersAndCaps(t *testing.T) {
	n := tn.Default()
	a := []string{"PHP", "php", " Laravel ", "", strings.Repeat("x", 51)}
	b := []string{"laravel", "Filament"}
	if got := n.Normalize(slices.Concat(a, b)); !slices.Equal(got, []string{"php", "laravel", "filament"}) {
		t.Errorf("Normalize = %v", got)
	}

	capped := n
	capped.Max, capped.MinLength = 2, 3
	if got := capped.Normalize([]string{"go", "rust", "zig", "java"}); !slices.Equal(got, []string{"rust", "zig"}) {
		t.Errorf("capped = %v", got)
	}
	n.Max = 0
	if got := n.Normalize([]string{"a"}); len(got) != 0 {
		t.Errorf("max 0 = %v", got)
	}
}

func TestRegisterReadsEnv(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{tn.New()}},
		laraveltest.Env(map[string]string{"TOPIC_NORMALIZER_MAX": "1"}))
	if got := tn.From(client.Context()).Normalize([]string{"a", "b"}); !slices.Equal(got, []string{"a"}) {
		t.Errorf("From = %v", got)
	}
}
