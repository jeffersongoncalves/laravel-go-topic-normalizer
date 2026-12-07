![Laravel Go Topic Normalizer](banners/laravel-go-topic-normalizer.png)

# Laravel Go Topic Normalizer

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-topic-normalizer?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-topic-normalizer/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-topic-normalizer/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-topic-normalizer/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-topic-normalizer?style=flat-square)](LICENSE.md)

Turn free-form tags and topics into unique, GitHub-style slugs in [Laravel for Go](https://go.laravel.com): transliterated, lowercased, hyphenated, length-filtered, de-duplicated and capped.

Go port of [jeffersongoncalves/laravel-topic-normalizer](https://github.com/jeffersongoncalves/laravel-topic-normalizer).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-topic-normalizer
```

```go
import topicnormalizer "github.com/jeffersongoncalves/laravel-go-topic-normalizer"

laravel.Options{
	Packages: []laravel.Package{topicnormalizer.New()},
}
```

## Configuration

| Env | Default | Meaning |
|---|---|---|
| `TOPIC_NORMALIZER_MAX` | `20` | Keep at most this many topics (GitHub's limit); `0` = none |
| `TOPIC_NORMALIZER_MAX_LENGTH` | `50` | Drop slugs longer than this |
| `TOPIC_NORMALIZER_MIN_LENGTH` | `0` | Drop slugs shorter than this (`0` = off) |

## Usage

```go
topics := topicnormalizer.From(r).Normalize(slices.Concat(repo.Topics, []string{"Laravel", "São Paulo"}))
// ["laravel", "sao-paulo", ...]

topicnormalizer.Slug("me@home")    // "me-at-home"
topicnormalizer.Default().Normalize(tags) // without the framework
```

`Normalize` keeps the first unique slugs in order. The PHP variadic lists and named `max:` options become one slice and the `Normalizer` fields (`n.Max = 5`).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
