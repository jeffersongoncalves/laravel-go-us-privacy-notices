![Laravel Go US Privacy Notices](banners/laravel-go-us-privacy-notices.png)

# Laravel Go US Privacy Notices

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-us-privacy-notices?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-us-privacy-notices/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-us-privacy-notices/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-us-privacy-notices/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-us-privacy-notices?style=flat-square)](LICENSE.md)

US state privacy notices for [Laravel for Go](https://go.laravel.com): register each processing purpose with the [laravel-go-us-privacy](https://github.com/jeffersongoncalves/laravel-go-us-privacy) models it uses, and get everything the privacy notice must disclose under the state laws: the categories of personal data, the purposes, the categories shared with third parties and those third parties, whether you sell personal data or use it for targeted advertising or profiling, the sensitive data you process, and how consumers exercise their rights and appeal. `PrivacyNotice` and `PrivacyChoices` render them in English or Spanish; `us-privacy:notices` prints them and warns which links you must post.

Go port of [jeffersongoncalves/laravel-us-privacy-notices](https://github.com/jeffersongoncalves/laravel-us-privacy-notices).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-us-privacy-notices
```

Register it next to `usprivacy.New` (the declared columns and their `sold` / `targeted_advertising` / `profiling` / `sensitive_type` details). It adds the `us_privacy_processing_activities` migration and `us-privacy:notices`.

```go
import (
	usprivacy "github.com/jeffersongoncalves/laravel-go-us-privacy"
	notices "github.com/jeffersongoncalves/laravel-go-us-privacy-notices"
)

laravel.Options{
	Packages: []laravel.Package{usprivacy.New(func(cfg *usprivacy.Config) { cfg.Models = models }), notices.New()},
}
```

| Env | Default | |
|---|---|---|
| `US_PRIVACY_BUSINESS_NAME` | `APP_NAME` | The business, as the notice names it |
| `US_PRIVACY_BUSINESS_CONTACT` | (none) | A contact shown next to the requests link |
| `US_PRIVACY_REQUESTS_URL` | (none) | Where consumers submit requests and appeals |

## Usage

```go
notices.Add(ctx, notices.Activity{
	Name: "Orders", Purpose: "Deliver purchases",
	DataCategories: []string{"contact data"}, Models: []string{"Customer"},
	Recipients: []notices.Recipient{{Name: "AdNet", Role: "third_party"}},
	Retention: "7 years",
})

p := notices.From(ctx)
n, _ := p.Export(ctx)                    // everything the notice discloses
html, _ := p.PrivacyNotice(ctx, notices.En, notices.Links{Choices: "/choices", Consent: "/consent"})
notices.PrivacyChoices(ctx, notices.Es, links) // the footer links you must post, or ""
notices.NeedsOptOutLink(ctx)             // you sell, target ads or profile
```

```bash
go run . us-privacy:notices [--json]
```

Errors come back as `error` (query errors).

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
