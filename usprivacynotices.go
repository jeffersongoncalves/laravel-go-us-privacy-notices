// Package usprivacynotices is US state privacy notices for Laravel for Go: register each
// processing purpose with the laravel-go-us-privacy models it uses, and get everything the
// privacy notice must disclose under the state laws: the categories of personal data, the
// purposes, the categories shared with third parties and those third parties, whether you sell
// personal data or use it for targeted advertising or profiling, the sensitive data you process,
// and how consumers exercise their rights and appeal. PrivacyNotice and PrivacyChoices render them
// in English or Spanish; us-privacy:notices prints them and warns which links you must post.
package usprivacynotices

import (
	"cmp"
	"context"
	"encoding/json"
	"flag"
	"slices"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"github.com/jeffersongoncalves/laravel-go-privacy"
)

// Recipient is who the data is disclosed to. Role: processor, third_party or affiliate.
type Recipient struct {
	Name string `json:"name"`
	Role string `json:"role,omitempty"`
}

// ProcessingActivity is one purpose for which you process personal data.
type ProcessingActivity struct {
	ID             int64
	Name           string
	Purpose        string
	Consumers      *db.JSON[[]string]
	DataCategories *db.JSON[[]string]
	Models         *db.JSON[[]string]
	Sources        *db.JSON[[]string]
	Recipients     *db.JSON[[]Recipient]
	Retention      *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (ProcessingActivity) TableName() string { return "us_privacy_processing_activities" }

// ThirdParties are the names of the recipients that are third parties: the notice lists them and
// the categories shared.
func (a ProcessingActivity) ThirdParties() []string {
	names := []string{}
	for _, r := range List(a.Recipients) {
		if r.Role == "third_party" {
			names = append(names, r.Name)
		}
	}
	return names
}

// Activity is a purpose to register.
type Activity struct {
	Name, Purpose string
	// Consumers such as customers, website visitors.
	Consumers []string
	// DataCategories as the notice names them (contact data, purchase history...).
	DataCategories []string
	// Models are privacy model names: their declared columns join in.
	Models     []string
	Sources    []string
	Recipients []Recipient
	Retention  string
}

// Business is the business, as the notice names it. The states require at least one secure and
// reliable way to submit requests (and to appeal), described in the notice.
type Business struct {
	// Name is US_PRIVACY_BUSINESS_NAME, default APP_NAME.
	Name string `json:"name,omitempty"`
	// Contact is US_PRIVACY_BUSINESS_CONTACT.
	Contact string `json:"contact,omitempty"`
	// RequestsURL is US_PRIVACY_REQUESTS_URL: used when Links.Requests is empty.
	RequestsURL string `json:"requests_url,omitempty"`
}

// Config is the business.
type Config struct{ Business Business }

// Package registers the us_privacy_processing_activities migration and us-privacy:notices.
// Register usprivacy.New too.
type Package struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Package { return &Package{configure: configure} }

// Register reads US_PRIVACY_BUSINESS_* and US_PRIVACY_REQUESTS_URL, adds the migration, the
// command and the service.
func (p *Package) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := Config{Business: Business{
		Name:    cmp.Or(env.String("US_PRIVACY_BUSINESS_NAME", ""), app.Config().App.Name),
		Contact: env.String("US_PRIVACY_BUSINESS_CONTACT", ""), RequestsURL: env.String("US_PRIVACY_REQUESTS_URL", ""),
	}}
	for _, c := range p.configure {
		c(&cfg)
	}
	p.config = cfg
	app.Services(p)
	app.Migrations(Migrations...)
	app.Commands(&NoticesCommand{})
	return nil
}

// From resolves the registered service.
func From(ctx context.Context) *Package { return laravel.ServicesOf[*Package](ctx) }

func jsonOf[T any](v T) *db.JSON[T] {
	j := db.NewJSON(v)
	return &j
}

// List is the value of a JSON list column (empty for NULL).
func List[T any](j *db.JSON[[]T]) []T {
	if j == nil || j.V == nil {
		return []T{}
	}
	return j.V
}

// Add registers a purpose.
func Add(ctx context.Context, a Activity) (ProcessingActivity, error) {
	activity := ProcessingActivity{Name: a.Name, Purpose: a.Purpose, Consumers: jsonOf(a.Consumers),
		DataCategories: jsonOf(a.DataCategories), Models: jsonOf(a.Models), Sources: jsonOf(a.Sources),
		Recipients: jsonOf(a.Recipients)}
	if a.Retention != "" {
		activity.Retention = &a.Retention
	}
	err := model.Create(ctx, &activity)
	return activity, err
}

// PersonalData is one declared column an activity processes.
type PersonalData struct {
	Table               string `json:"table"`
	Column              string `json:"column"`
	SensitiveType       string `json:"sensitive_type,omitempty"`
	Sensitive           bool   `json:"sensitive"`
	Sold                bool   `json:"sold"`
	TargetedAdvertising bool   `json:"targeted_advertising"`
	Profiling           bool   `json:"profiling"`
	Retention           string `json:"retention,omitempty"`
}

// Disclosed is one purpose, as the notice discloses it.
type Disclosed struct {
	Name           string   `json:"name"`
	Purpose        string   `json:"purpose"`
	Consumers      []string `json:"consumers"`
	DataCategories []string `json:"data_categories"`
	// Sensitive are the sensitive data types of its columns.
	Sensitive    []string       `json:"sensitive"`
	PersonalData []PersonalData `json:"personal_data"`
	Sources      []string       `json:"sources"`
	Recipients   []Recipient    `json:"recipients"`
	Retention    string         `json:"retention,omitempty"`
}

// Notice is everything the privacy notice discloses.
type Notice struct {
	Business       Business `json:"business"`
	DataCategories []string `json:"data_categories"`
	// Sensitive are the sensitive data types of the declared columns ("other" when undeclared).
	Sensitive           []string    `json:"sensitive"`
	Sells               bool        `json:"sells"`
	TargetedAdvertising bool        `json:"targeted_advertising"`
	Profiling           bool        `json:"profiling"`
	ThirdParties        []string    `json:"third_parties"`
	SharedCategories    []string    `json:"shared_categories"`
	Activities          []Disclosed `json:"activities"`
	// UpdatedAt is the latest change of an activity (zero without activities).
	UpdatedAt time.Time `json:"-"`
}

type row = map[string]string

func sensitive(r row) bool { return r["category"] == "sensitive" }

// sensitiveTypes are the sensitive data types of rows ("other" when undeclared), sorted, unique.
func sensitiveTypes(rows []row) []string {
	var types []string
	for _, r := range rows {
		if sensitive(r) {
			types = append(types, cmp.Or(r["sensitive_type"], "other"))
		}
	}
	return unique(types)
}

func unique(values []string) []string {
	out := []string{}
	for _, v := range values {
		if v != "" {
			out = append(out, v)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func inventoryAny(ctx context.Context, check func(row) bool) bool {
	return slices.ContainsFunc(privacy.From(ctx).Inventory(), check)
}

// Sells reports a declared column that is sold.
func Sells(ctx context.Context) bool {
	return inventoryAny(ctx, func(r row) bool { return r["sold"] == "true" })
}

// TargetsAdvertising reports a declared column used for targeted advertising.
func TargetsAdvertising(ctx context.Context) bool {
	return inventoryAny(ctx, func(r row) bool { return r["targeted_advertising"] == "true" })
}

// Profiles reports a declared column used for profiling.
func Profiles(ctx context.Context) bool {
	return inventoryAny(ctx, func(r row) bool { return r["profiling"] == "true" })
}

// ProcessesSensitive reports a declared sensitive column.
func ProcessesSensitive(ctx context.Context) bool { return inventoryAny(ctx, sensitive) }

// NeedsOptOutLink: the "Your Privacy Choices" (opt-out) link is needed when you sell, target ads
// or profile.
func NeedsOptOutLink(ctx context.Context) bool {
	return Sells(ctx) || TargetsAdvertising(ctx) || Profiles(ctx)
}

// Export returns everything the privacy notice discloses, activities by name, each with its
// declared columns.
func (p *Package) Export(ctx context.Context) (Notice, error) {
	activities, err := model.Query[ProcessingActivity]().OrderBy("name").Get(ctx)
	if err != nil {
		return Notice{}, err
	}
	inventory := privacy.From(ctx).Inventory()
	n := Notice{Business: p.config.Business, Sells: Sells(ctx), TargetedAdvertising: TargetsAdvertising(ctx),
		Profiling: Profiles(ctx), Sensitive: sensitiveTypes(inventory), Activities: []Disclosed{}}
	var categories, thirdParties, shared []string
	for _, a := range activities {
		if a.UpdatedAt.After(n.UpdatedAt) {
			n.UpdatedAt = a.UpdatedAt
		}
		categories = append(categories, List(a.DataCategories)...)
		if parties := a.ThirdParties(); len(parties) > 0 {
			thirdParties = append(thirdParties, parties...)
			shared = append(shared, List(a.DataCategories)...)
		}
		var rows []row
		columns := []PersonalData{}
		for _, r := range inventory {
			if slices.Contains(List(a.Models), r["model"]) {
				rows = append(rows, r)
				columns = append(columns, PersonalData{Table: r["table"], Column: r["column"], SensitiveType: r["sensitive_type"],
					Sensitive: sensitive(r), Sold: r["sold"] == "true", TargetedAdvertising: r["targeted_advertising"] == "true",
					Profiling: r["profiling"] == "true", Retention: r["retention"]})
			}
		}
		d := Disclosed{Name: a.Name, Purpose: a.Purpose, Consumers: List(a.Consumers), DataCategories: List(a.DataCategories),
			Sensitive: sensitiveTypes(rows), PersonalData: columns, Sources: List(a.Sources), Recipients: List(a.Recipients)}
		if a.Retention != nil {
			d.Retention = *a.Retention
		}
		n.Activities = append(n.Activities, d)
	}
	n.DataCategories, n.ThirdParties, n.SharedCategories = unique(categories), unique(thirdParties), unique(shared)
	return n, nil
}

func joined(values []string, empty string) string {
	if len(values) == 0 {
		return empty
	}
	return strings.Join(values, ", ")
}

// NoticesCommand is us-privacy:notices [--json].
type NoticesCommand struct{ json bool }

func (*NoticesCommand) Name() string { return "us-privacy:notices" }
func (*NoticesCommand) Description() string {
	return "Show what your privacy notice discloses under the US state privacy laws"
}
func (c *NoticesCommand) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&c.json, "json", false, "Print everything the privacy notice discloses, as JSON")
}
func (c *NoticesCommand) Run(ctx context.Context, out *console.Console) error {
	n, err := From(ctx).Export(ctx)
	if err != nil {
		return err
	}
	if c.json {
		b, err := json.MarshalIndent(n, "", "  ")
		if err != nil {
			return err
		}
		out.Line(string(b))
		return nil
	}
	out.Line("Activity | Purpose | Categories | Recipients | Retention")
	for _, a := range n.Activities {
		var recipients []string
		for _, r := range a.Recipients {
			recipients = append(recipients, r.Name)
		}
		out.Linef("%s | %s | %s | %s | %s", a.Name, a.Purpose, joined(a.DataCategories, "-"), joined(recipients, "-"),
			cmp.Or(a.Retention, "-"))
	}
	out.Linef("Third parties: %s. Sensitive: %s.", joined(n.ThirdParties, "none"), joined(n.Sensitive, "none"))
	if n.Sells || n.TargetedAdvertising || n.Profiling {
		out.Warn(`You sell personal data, target ads or profile: disclose it and post a "Your Privacy Choices" opt-out link.`)
	}
	if len(n.Sensitive) > 0 {
		out.Warn("You process sensitive data: most states require the consumer's consent first (laravel-go-us-privacy-opt-out).")
	}
	return nil
}

// Migrations creates us_privacy_processing_activities; Register adds it.
var Migrations = []db.Migration{{Name: "2026_12_07_995000_create_us_privacy_processing_activities_table", Run: func(ctx context.Context) error {
	return schema.Create(ctx, "us_privacy_processing_activities", func(t *schema.Blueprint) {
		t.ID()
		t.String("name")
		t.Text("purpose")
		t.JSON("consumers").Nullable()
		t.JSON("data_categories").Nullable()
		// Privacy models used by this purpose: their declared columns join in.
		t.JSON("models").Nullable()
		t.JSON("sources").Nullable()
		t.JSON("recipients").Nullable()
		t.String("retention").Nullable()
		t.Timestamps()
	})
}}}
