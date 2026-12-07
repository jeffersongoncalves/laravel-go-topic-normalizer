// Package topicnormalizer turns free-form tags/topics into unique, GitHub-style slugs for
// Laravel for Go: transliterated, lowercased, hyphenated, length-filtered, de-duplicated
// and capped.
package topicnormalizer

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/str"
)

// Normalizer holds the limits.
type Normalizer struct {
	Max       int // keep at most this many topics. TOPIC_NORMALIZER_MAX, default 20 (GitHub's limit)
	MaxLength int // drop slugs longer than this. TOPIC_NORMALIZER_MAX_LENGTH, default 50
	MinLength int // drop slugs shorter than this (0 = off). TOPIC_NORMALIZER_MIN_LENGTH, default 0
}

// Default returns the limits without env vars.
func Default() Normalizer { return Normalizer{Max: 20, MaxLength: 50} }

// Normalize slugifies each topic and keeps the first Max unique ones within the length
// limits, in order. Pass several lists with slices.Concat.
func (n Normalizer) Normalize(topics []string) []string {
	out := []string{}
	if n.Max <= 0 {
		return out
	}
	seen := map[string]bool{}
	for _, raw := range topics {
		topic := Slug(raw)
		if topic == "" || len(topic) > n.MaxLength || (n.MinLength > 0 && len(topic) < n.MinLength) || seen[topic] {
			continue
		}
		seen[topic] = true
		out = append(out, topic)
		if len(out) >= n.Max {
			break
		}
	}
	return out
}

// Slug is Laravel's Str::slug: ASCII transliteration, _ → -, @ → -at-, other punctuation
// removed, whitespace/hyphen runs collapsed, edges trimmed.
func Slug(value string) string {
	ascii := strings.ToLower(str.ASCII(strings.TrimSpace(value)))
	ascii = strings.NewReplacer("_", "-", "@", "-at-").Replace(ascii)
	var b strings.Builder
	for _, c := range ascii {
		switch {
		case c >= 'a' && c <= 'z' || c >= '0' && c <= '9':
			b.WriteRune(c)
		case (c == '-' || c == ' ' || c == '\t' || c == '\n' || c == '\r') && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	return strings.Trim(b.String(), "-")
}

// Package registers a Normalizer built from TOPIC_NORMALIZER_*.
type Package struct {
	configure []func(n *Normalizer)
	n         Normalizer
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(n *Normalizer)) *Package {
	p := &Package{configure: configure, n: Default()}
	for _, c := range configure {
		c(&p.n)
	}
	return p
}

// Register reads TOPIC_NORMALIZER_* and binds the package.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	n := Default()
	n.Max = env.Int("TOPIC_NORMALIZER_MAX", n.Max)
	n.MaxLength = env.Int("TOPIC_NORMALIZER_MAX_LENGTH", n.MaxLength)
	n.MinLength = env.Int("TOPIC_NORMALIZER_MIN_LENGTH", n.MinLength)
	for _, c := range p.configure {
		c(&n)
	}
	p.n = n
	app.Services(p)
	return nil
}

// From returns the registered normalizer.
func From(ctx context.Context) Normalizer { return laravel.ServicesOf[*Package](ctx).n }
