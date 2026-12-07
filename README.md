![Laravel Go Intercom](banners/laravel-go-intercom.png)

# Laravel Go Intercom

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-intercom?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-intercom/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-intercom/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-intercom/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-intercom?style=flat-square)](LICENSE.md)

[Intercom](https://developers.intercom.com/docs/references/rest-api/api.intercom.io) REST API client for [Laravel for Go](https://go.laravel.com): contacts, conversations, messages, companies, tags, articles, admins and events.

Go port of [jeffersongoncalves/laravel-intercom](https://github.com/jeffersongoncalves/laravel-intercom).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-intercom
```

```go
import "github.com/jeffersongoncalves/laravel-go-intercom"

laravel.Options{
	Packages: []laravel.Package{intercom.New()},
}
```

| Env | Default | |
|---|---|---|
| `INTERCOM_API_KEY` | | Access token, sent as a bearer token |
| `INTERCOM_API_VERSION` | `2.11` | `Intercom-Version` header |
| `INTERCOM_DEFAULT_PER_PAGE` | `15` | Page size of list calls |
| `INTERCOM_API_URL` | `https://api.intercom.io` | EU: `https://api.eu.intercom.io` |

## Usage

```go
ic := intercom.From(ctx)

// Contacts, Conversations, Companies, Articles, Admins and Tags share one Resource API.
ic.Contacts().Create(ctx, map[string]any{"email": "ann@acme.com"}) // role defaults to "user"
ic.Contacts().Get(ctx, "c1")
ic.Contacts().Update(ctx, "c1", map[string]any{"name": "Ann Lee"})
ic.Contacts().Delete(ctx, "c1")
ic.Contacts().Search(ctx, "email", "=", "ann@acme.com")
ic.Companies().List(ctx, intercom.Page{PerPage: 50, StartingAfter: "abc"})

ic.Reply(ctx, "42", "Hi!", "7")             // conversation, body, admin
ic.CloseConversation(ctx, "42", "7", "Done")
ic.SendMessage(ctx, "Welcome!", "7", "u1", "inapp")

ic.CreateTag(ctx, "vip")
ic.TagContact(ctx, "c1", "t1")
ic.UntagContact(ctx, "c1", "t1")

ic.TrackEvent(ctx, "signed-up", "u1", 0, map[string]any{"plan": "pro"}) // 0 = now
ic.Events(ctx, "u1", 0)
```

Results are the decoded JSON body. Errors come back as `error`: `ErrMissingEmail` (nothing sent), `*APIError` with Intercom's first error message, the status and the body, or the HTTP error. `ic.Get`, `ic.Post`, `ic.Put` and `ic.Delete` call any other endpoint. `intercom.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
