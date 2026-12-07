package intercom_test

import (
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-intercom"
)

func client() *intercom.Client {
	cfg := intercom.DefaultConfig()
	cfg.APIKey = "tok"
	return intercom.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{intercom.New()}})
	http := httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"type": "contact", "id": "c1"}))
	ctx := app.Context()
	c := client()

	if _, err := c.Contacts().Create(ctx, map[string]any{"email": "ann@acme.com"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Companies().List(ctx, intercom.Page{StartingAfter: "abc"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Contacts().Search(ctx, "email", "=", "ann@acme.com"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Reply(ctx, "42", "Hi!", "7"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.TrackEvent(ctx, "signed-up", "u1", 0, nil); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	if sent[0].URL != "https://api.intercom.io/contacts" || !sent[0].HasHeader("Authorization", "Bearer tok") ||
		!sent[0].HasHeader("Intercom-Version", "2.11") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	contact, _ := sent[0].JSON[map[string]any]()
	if !reflect.DeepEqual(contact, map[string]any{"email": "ann@acme.com", "role": "user"}) {
		t.Errorf("contact = %v", contact)
	}
	if sent[1].URL != "https://api.intercom.io/companies?per_page=15&starting_after=abc" {
		t.Errorf("sent[1] = %s", sent[1].URL)
	}
	search, _ := sent[2].JSON[map[string]any]()
	if !reflect.DeepEqual(search, map[string]any{"query": map[string]any{"field": "email", "operator": "=", "value": "ann@acme.com"}}) {
		t.Errorf("search = %v", search)
	}
	if reply, _ := sent[3].JSON[map[string]any](); reply["message_type"] != "comment" {
		t.Errorf("reply = %v", reply)
	}
	if event, _ := sent[4].JSON[map[string]any](); event["created_at"].(float64) <= 1_700_000_000 {
		t.Errorf("event = %v", event)
	}
}

func TestErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{
		"type": "error.list", "errors": []any{map[string]any{"code": "unauthorized", "message": "Access Token Invalid"}}}).WithStatus(401))
	ctx := app.Context()
	c := client()

	if _, err := c.Contacts().Create(ctx, map[string]any{"name": "Ann"}); !errors.Is(err, intercom.ErrMissingEmail) {
		t.Errorf("err = %v", err)
	}
	_, err := c.Admins().List(ctx, intercom.Page{})
	var api *intercom.APIError
	if !errors.As(err, &api) || api.Status != 401 || api.Message != "Access Token Invalid" {
		t.Errorf("err = %v", err)
	}
}
