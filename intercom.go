// Package intercom is an Intercom REST API client for Laravel for Go: contacts, conversations,
// messages, companies, tags, articles, admins and events.
package intercom

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from INTERCOM_* env vars.
type Config struct {
	// APIKey (INTERCOM_API_KEY) is the access token.
	APIKey string
	// APIVersion (INTERCOM_API_VERSION) is the Intercom-Version header, default 2.11.
	APIVersion string
	// DefaultPerPage (INTERCOM_DEFAULT_PER_PAGE) is the page size of list calls, default 15.
	DefaultPerPage int
	// APIURL (INTERCOM_API_URL), default https://api.intercom.io (EU: https://api.eu.intercom.io).
	APIURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{APIVersion: "2.11", DefaultPerPage: 15, APIURL: "https://api.intercom.io"}
}

// ErrMissingEmail is returned, before sending anything, when a contact has no email.
var ErrMissingEmail = errors.New(`The "email" attribute is required.`)

// APIError is a call Intercom refused: its first error's message, the HTTP status and the body.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any
}

func (e *APIError) Error() string { return e.Message }

// Page is cursor paging: PerPage (0 = the configured default) and StartingAfter.
type Page struct {
	PerPage       int
	StartingAfter string
}

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads INTERCOM_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("INTERCOM_API_KEY", "")
	cfg.APIVersion = cmp.Or(env.String("INTERCOM_API_VERSION", ""), cfg.APIVersion)
	cfg.DefaultPerPage = env.Int("INTERCOM_DEFAULT_PER_PAGE", cfg.DefaultPerPage)
	cfg.APIURL = cmp.Or(env.String("INTERCOM_API_URL", ""), cfg.APIURL)
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

func (c *Client) send(ctx context.Context, method, path string, query url.Values, body any) (map[string]any, error) {
	req := httpclient.BaseURL(strings.TrimRight(c.config.APIURL, "/")).
		Token(c.config.APIKey).
		AcceptJSON().
		Header("Intercom-Version", c.config.APIVersion)
	if query != nil {
		req = req.Query(query)
	}
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[map[string]any]()
	if res.Failed() {
		message := fmt.Sprintf("Intercom API error (HTTP %d).", res.Status)
		if errs, ok := data["errors"].([]any); ok && len(errs) > 0 {
			if first, ok := errs[0].(map[string]any); ok {
				if m, ok := first["message"].(string); ok {
					message = m
				}
			}
		}
		return nil, &APIError{Status: res.Status, Message: message, Body: data}
	}
	return data, nil
}

// Get calls any GET endpoint.
func (c *Client) Get(ctx context.Context, path string, query url.Values) (map[string]any, error) {
	return c.send(ctx, http.MethodGet, path, query, nil)
}

// Post calls any POST endpoint with a JSON body.
func (c *Client) Post(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.send(ctx, http.MethodPost, path, nil, body)
}

// Put calls any PUT endpoint with a JSON body.
func (c *Client) Put(ctx context.Context, path string, body any) (map[string]any, error) {
	return c.send(ctx, http.MethodPut, path, nil, body)
}

// Delete calls any DELETE endpoint.
func (c *Client) Delete(ctx context.Context, path string) (map[string]any, error) {
	return c.send(ctx, http.MethodDelete, path, nil, nil)
}

// Resource is one REST collection (/contacts, /companies, ...).
type Resource struct {
	client *Client
	name   string
}

func (c *Client) Contacts() Resource      { return Resource{c, "contacts"} }
func (c *Client) Conversations() Resource { return Resource{c, "conversations"} }
func (c *Client) Companies() Resource     { return Resource{c, "companies"} }
func (c *Client) Articles() Resource      { return Resource{c, "articles"} }
func (c *Client) Admins() Resource        { return Resource{c, "admins"} }
func (c *Client) Tags() Resource          { return Resource{c, "tags"} }

func (r Resource) path(id string) string {
	if id == "" {
		return "/" + r.name
	}
	return "/" + r.name + "/" + url.PathEscape(id)
}

// List returns one page of the collection.
func (r Resource) List(ctx context.Context, page Page) (map[string]any, error) {
	q := url.Values{"per_page": {strconv.Itoa(cmp.Or(page.PerPage, r.client.config.DefaultPerPage))}}
	if page.StartingAfter != "" {
		q.Set("starting_after", page.StartingAfter)
	}
	return r.client.Get(ctx, r.path(""), q)
}

func (r Resource) Get(ctx context.Context, id string) (map[string]any, error) {
	return r.client.Get(ctx, r.path(id), nil)
}

// Create adds an item. Contacts need "email" ("role" defaults to "user"); companies need
// "company_id"; articles need "title" and "author_id".
func (r Resource) Create(ctx context.Context, attributes map[string]any) (map[string]any, error) {
	body := map[string]any{}
	for k, v := range attributes {
		body[k] = v
	}
	if r.name == "contacts" {
		if email, _ := body["email"].(string); email == "" {
			return nil, ErrMissingEmail
		}
		if _, ok := body["role"]; !ok {
			body["role"] = "user"
		}
	}
	return r.client.Post(ctx, r.path(""), body)
}

func (r Resource) Update(ctx context.Context, id string, attributes map[string]any) (map[string]any, error) {
	return r.client.Put(ctx, r.path(id), attributes)
}

func (r Resource) Delete(ctx context.Context, id string) (map[string]any, error) {
	return r.client.Delete(ctx, r.path(id))
}

// Search is a simple search (contacts, conversations): field operator value, e.g. ("email", "=", ..).
func (r Resource) Search(ctx context.Context, field, operator string, value any) (map[string]any, error) {
	return r.client.Post(ctx, r.path("search"), map[string]any{
		"query": map[string]any{"field": field, "operator": operator, "value": value}})
}

func (c *Client) CreateTag(ctx context.Context, name string) (map[string]any, error) {
	return c.Post(ctx, "/tags", map[string]any{"name": name})
}

func (c *Client) TagContact(ctx context.Context, contactID, tagID string) (map[string]any, error) {
	return c.Post(ctx, "/contacts/"+url.PathEscape(contactID)+"/tags", map[string]any{"id": tagID})
}

func (c *Client) UntagContact(ctx context.Context, contactID, tagID string) (map[string]any, error) {
	return c.Delete(ctx, "/contacts/"+url.PathEscape(contactID)+"/tags/"+url.PathEscape(tagID))
}

// Reply posts an admin reply (comment) on a conversation.
func (c *Client) Reply(ctx context.Context, conversationID, body, adminID string) (map[string]any, error) {
	return c.Post(ctx, "/conversations/"+url.PathEscape(conversationID)+"/reply",
		map[string]any{"message_type": "comment", "type": "admin", "admin_id": adminID, "body": body})
}

func (c *Client) CloseConversation(ctx context.Context, conversationID, adminID, body string) (map[string]any, error) {
	return c.Post(ctx, "/conversations/"+url.PathEscape(conversationID)+"/parts",
		map[string]any{"message_type": "close", "type": "admin", "admin_id": adminID, "body": body})
}

// SendMessage sends an admin-initiated message to a user; kind is inapp or email.
func (c *Client) SendMessage(ctx context.Context, body, adminID, toUser, kind string) (map[string]any, error) {
	return c.Post(ctx, "/messages", map[string]any{
		"message_type": kind,
		"body":         body,
		"from":         map[string]any{"type": "admin", "id": adminID},
		"to":           map[string]any{"type": "user", "id": toUser},
	})
}

// TrackEvent tracks an event for a user; createdAt (Unix seconds) 0 means now, nil metadata is
// not sent.
func (c *Client) TrackEvent(ctx context.Context, name, userID string, createdAt int64, metadata map[string]any) (map[string]any, error) {
	body := map[string]any{"event_name": name, "user_id": userID, "created_at": cmp.Or(createdAt, date.Now(ctx).Unix())}
	if metadata != nil {
		body["metadata"] = metadata
	}
	return c.Post(ctx, "/events", body)
}

// Events lists a user's events; perPage 0 is not sent.
func (c *Client) Events(ctx context.Context, userID string, perPage int) (map[string]any, error) {
	q := url.Values{"type": {"user"}, "user_id": {userID}}
	if perPage > 0 {
		q.Set("per_page", strconv.Itoa(perPage))
	}
	return c.Get(ctx, "/events", q)
}
