package usprivacynotices_test

import (
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-privacy"
	usprivacy "github.com/jeffersongoncalves/laravel-go-us-privacy"
	notices "github.com/jeffersongoncalves/laravel-go-us-privacy-notices"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestDisclosesSharingFlagsAndLinks(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{
			usprivacy.New(func(cfg *usprivacy.Config) {
				cfg.Models = []privacy.Model{{Name: "Customer", Table: "customers", Fields: []privacy.Field{
					usprivacy.Describe(privacy.Field{Column: "email"}, usprivacy.Details{TargetedAdvertising: true}),
					usprivacy.Describe(privacy.Field{Column: "location"}, usprivacy.Details{SensitiveType: usprivacy.PreciseGeolocation}),
				}}}
			}),
			notices.New(),
		},
	}, laraveltest.Env(map[string]string{
		"APP_KEY":                  "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"DATABASE_URL":             "sqlite::memory:",
		"US_PRIVACY_BUSINESS_NAME": "Acme & Co",
		"US_PRIVACY_REQUESTS_URL":  "/privacy/requests",
	}), laraveltest.RefreshDatabase)
	ctx := client.Context()
	p := notices.From(ctx)

	must(notices.Add(ctx, notices.Activity{
		Name: "Orders", Purpose: "Deliver purchases", DataCategories: []string{"contact data"}, Models: []string{"Customer"},
		Sources:    []string{"Directly from you"},
		Recipients: []notices.Recipient{{Name: "ShipFast", Role: "processor"}, {Name: "AdNet", Role: "third_party"}},
		Retention:  "7 years",
	}))

	n := must(p.Export(ctx))
	if n.Sensitive[0] != "precise_geolocation" || !n.TargetedAdvertising || n.Sells || n.ThirdParties[0] != "AdNet" ||
		n.SharedCategories[0] != "contact data" || len(n.Activities[0].PersonalData) != 2 {
		t.Errorf("notice = %+v", n)
	}
	if !notices.NeedsOptOutLink(ctx) || !notices.ProcessesSensitive(ctx) {
		t.Error("flags")
	}
	client.Command("us-privacy:notices").AssertSuccessful().
		AssertOutputContains("Orders | Deliver purchases | contact data | ShipFast, AdNet | 7 years").
		AssertOutputContains("Third parties: AdNet. Sensitive: precise_geolocation.")

	html := must(p.PrivacyNotice(ctx, notices.En, notices.Links{Choices: "/choices", Consent: "/consent"}))
	for _, want := range []string{
		`<article class="us-privacy-notice">`, "Acme &amp; Co", "Sensitive data: precise geolocation.",
		"ShipFast (processor), AdNet (third party)", "Third parties: AdNet.",
		"We process personal data for targeted advertising.", `<a href="/privacy/requests">Submit a request</a>`,
		`<a href="/choices">Your Privacy Choices</a>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("notice misses %q", want)
		}
	}
	if strings.Contains(html, "We sell personal data.") {
		t.Error("does not sell")
	}
	es := must(p.PrivacyNotice(ctx, notices.Es, notices.Links{}))
	if !strings.Contains(es, "Aviso de privacidad") || !strings.Contains(es, "geolocalización precisa") {
		t.Error("Spanish")
	}
	if notices.PrivacyChoices(ctx, notices.En, notices.Links{}) != "" {
		t.Error("no links")
	}
}
