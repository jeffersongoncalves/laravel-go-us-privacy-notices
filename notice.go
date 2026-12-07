package usprivacynotices

import (
	"cmp"
	"context"
	"fmt"
	"html"
	"strings"
)

// Locale is the language of the notices.
type Locale string

const (
	En Locale = "en"
	Es Locale = "es"
)

// Links are where the links go; a link without a URL isn't shown.
type Links struct {
	// Requests is where consumers submit requests (default US_PRIVACY_REQUESTS_URL).
	Requests string
	// Choices is "Your Privacy Choices": opt out of sale, targeted advertising and profiling.
	Choices string
	// Consent is where consumers manage their consent for sensitive data.
	Consent string
}

type texts struct {
	title, updatedAt, intro, collected, none, sensitive, processing, purpose, categories, sources,
	recipients, retention, thirdParties, noThirdParties, shared, thirdPartiesList, saleAds, noSaleAds,
	sells, targetedAdvertising, profiling, optOutHow, rights, rightsNote, how, requestsLink, appeal,
	noDiscrimination, choices, sensitiveConsent string
	rightsList []string
	labels     map[string]string
}

var en = texts{
	title:               "Privacy notice",
	updatedAt:           "Last updated on :date.",
	intro:               "This notice explains how :name processes your personal data and the rights you have under the privacy laws of your state.",
	collected:           "Personal data we process",
	none:                "None.",
	sensitive:           "Sensitive data: :types. We process it only with your consent where your state requires it.",
	processing:          "Why we process it",
	purpose:             "Purpose",
	categories:          "Categories of personal data",
	sources:             "Where it comes from",
	recipients:          "Who we share it with",
	retention:           "How long we keep it",
	thirdParties:        "Sharing with third parties",
	noThirdParties:      "We do not share your personal data with third parties.",
	shared:              "We share these categories of personal data with third parties: :categories.",
	thirdPartiesList:    "Third parties: :names.",
	saleAds:             "Sale, targeted advertising and profiling",
	noSaleAds:           "We do not sell your personal data, use it for targeted advertising, or use it for profiling that produces legal or similarly significant effects.",
	sells:               "We sell personal data.",
	targetedAdvertising: "We process personal data for targeted advertising.",
	profiling:           "We use personal data for profiling in furtherance of decisions that produce legal or similarly significant effects.",
	optOutHow:           "You can opt out at any time with the link below or with a Global Privacy Control signal from your browser.",
	rights:              "Your rights",
	rightsList: []string{
		"Confirm whether we process your personal data and access it",
		"Correct inaccurate personal data",
		"Delete your personal data",
		"Get a copy of your personal data in a portable format",
		"Opt out of the sale of your personal data, targeted advertising and profiling",
	},
	rightsNote:       "Some rights depend on your state.",
	how:              "To exercise your rights:",
	requestsLink:     "Submit a request",
	appeal:           "If we decline to act on your request, you can appeal our decision by replying to our answer or through the same request page. We will tell you in writing what we decided, and why. If we deny the appeal, you can contact your state attorney general.",
	noDiscrimination: "We will not discriminate against you for exercising these rights.",
	choices:          "Your Privacy Choices",
	sensitiveConsent: "Manage your consent for sensitive data",
	labels: map[string]string{
		"racial_or_ethnic_origin":         "racial or ethnic origin",
		"religious_beliefs":               "religious beliefs",
		"health":                          "health data",
		"sex_life_or_orientation":         "sex life or sexual orientation",
		"citizenship_or_immigration":      "citizenship or immigration status",
		"genetic":                         "genetic data",
		"biometric":                       "biometric data",
		"known_child":                     "data of a known child",
		"precise_geolocation":             "precise geolocation",
		"national_origin":                 "national origin",
		"transgender_or_nonbinary_status": "transgender or nonbinary status",
		"crime_victim_status":             "status as a crime victim",
		"financial_account":               "financial account data",
		"government_identifier":           "government identifiers",
		"union_membership":                "union membership",
		"neural_data":                     "neural data",
		"consumer_health":                 "consumer health data",
		"other":                           "other sensitive data",
		"processor":                       "processor",
		"third_party":                     "third party",
		"affiliate":                       "affiliate",
	},
}

var es = texts{
	title:               "Aviso de privacidad",
	updatedAt:           "Última actualización: :date.",
	intro:               "Este aviso explica cómo :name trata sus datos personales y los derechos que tiene según las leyes de privacidad de su estado.",
	collected:           "Datos personales que tratamos",
	none:                "Ninguno.",
	sensitive:           "Datos sensibles: :types. Solo los tratamos con su consentimiento cuando su estado lo exige.",
	processing:          "Por qué los tratamos",
	purpose:             "Finalidad",
	categories:          "Categorías de datos personales",
	sources:             "De dónde provienen",
	recipients:          "Con quién los compartimos",
	retention:           "Cuánto tiempo los conservamos",
	thirdParties:        "Compartir con terceros",
	noThirdParties:      "No compartimos sus datos personales con terceros.",
	shared:              "Compartimos estas categorías de datos personales con terceros: :categories.",
	thirdPartiesList:    "Terceros: :names.",
	saleAds:             "Venta, publicidad dirigida y elaboración de perfiles",
	noSaleAds:           "No vendemos sus datos personales, no los usamos para publicidad dirigida ni para elaborar perfiles que produzcan efectos legales o similarmente significativos.",
	sells:               "Vendemos datos personales.",
	targetedAdvertising: "Tratamos datos personales para publicidad dirigida.",
	profiling:           "Usamos datos personales para elaborar perfiles en apoyo de decisiones que producen efectos legales o similarmente significativos.",
	optOutHow:           "Puede excluirse en cualquier momento con el enlace de abajo o con una señal Global Privacy Control de su navegador.",
	rights:              "Sus derechos",
	rightsList: []string{
		"Confirmar si tratamos sus datos personales y acceder a ellos",
		"Corregir datos personales inexactos",
		"Eliminar sus datos personales",
		"Obtener una copia de sus datos personales en un formato portable",
		"Excluirse de la venta de sus datos personales, de la publicidad dirigida y de la elaboración de perfiles",
	},
	rightsNote:       "Algunos derechos dependen de su estado.",
	how:              "Para ejercer sus derechos:",
	requestsLink:     "Enviar una solicitud",
	appeal:           "Si nos negamos a atender su solicitud, puede apelar nuestra decisión respondiendo a nuestra respuesta o desde la misma página de solicitudes. Le comunicaremos por escrito lo que decidimos y por qué. Si rechazamos la apelación, puede comunicarse con el fiscal general de su estado.",
	noDiscrimination: "No lo discriminaremos por ejercer estos derechos.",
	choices:          "Sus opciones de privacidad",
	sensitiveConsent: "Gestionar su consentimiento para datos sensibles",
	labels: map[string]string{
		"racial_or_ethnic_origin":         "origen racial o étnico",
		"religious_beliefs":               "creencias religiosas",
		"health":                          "datos de salud",
		"sex_life_or_orientation":         "vida sexual u orientación sexual",
		"citizenship_or_immigration":      "ciudadanía o situación migratoria",
		"genetic":                         "datos genéticos",
		"biometric":                       "datos biométricos",
		"known_child":                     "datos de un menor conocido",
		"precise_geolocation":             "geolocalización precisa",
		"national_origin":                 "origen nacional",
		"transgender_or_nonbinary_status": "condición de persona transgénero o no binaria",
		"crime_victim_status":             "condición de víctima de un delito",
		"financial_account":               "datos de cuentas financieras",
		"government_identifier":           "identificadores oficiales",
		"union_membership":                "afiliación sindical",
		"neural_data":                     "datos neuronales",
		"consumer_health":                 "datos de salud del consumidor",
		"other":                           "otros datos sensibles",
		"processor":                       "encargado",
		"third_party":                     "tercero",
		"affiliate":                       "afiliada",
	},
}

func textsFor(locale Locale) *texts {
	if locale == Es {
		return &es
	}
	return &en
}

func (t *texts) label(key string) string { return cmp.Or(t.labels[key], key) }

var e = html.EscapeString

// PrivacyChoices are the links you must post: "Your Privacy Choices" when you sell, target ads or
// profile; the sensitive data consent when you process sensitive data. Empty when none applies.
func PrivacyChoices(ctx context.Context, locale Locale, links Links) string {
	t := textsFor(locale)
	var inner strings.Builder
	if links.Choices != "" && NeedsOptOutLink(ctx) {
		fmt.Fprintf(&inner, `<a href="%s">%s</a>`, e(links.Choices), e(t.choices))
	}
	if links.Consent != "" && ProcessesSensitive(ctx) {
		fmt.Fprintf(&inner, `<a href="%s">%s</a>`, e(links.Consent), e(t.sensitiveConsent))
	}
	if inner.Len() == 0 {
		return ""
	}
	return `<nav class="us-privacy-choices">` + inner.String() + "</nav>"
}

// PrivacyNotice renders the privacy notice as an HTML <article class="us-privacy-notice">: the
// personal data processed, each purpose, sharing with third parties, sale/targeted
// advertising/profiling, the rights, how to make a request and appeal, and the choices links.
func (p *Package) PrivacyNotice(ctx context.Context, locale Locale, links Links) (string, error) {
	t := textsFor(locale)
	n, err := p.Export(ctx)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	w := func(format string, args ...any) { fmt.Fprintf(&out, format, args...) }
	para := func(text string) { w("<p>%s</p>", e(text)) }
	entry := func(term, value string) { w("<dt>%s</dt><dd>%s</dd>", e(term), e(value)) }

	w(`<article class="us-privacy-notice"><h2>%s</h2>`, e(t.title))
	if !n.UpdatedAt.IsZero() {
		para(strings.ReplaceAll(t.updatedAt, ":date", n.UpdatedAt.Format("01/02/2006")))
	}
	if n.Business.Name != "" {
		para(strings.ReplaceAll(t.intro, ":name", n.Business.Name))
	}

	w("<section><h3>%s</h3>", e(t.collected))
	if len(n.DataCategories) == 0 {
		para(t.none)
	} else {
		para(strings.Join(n.DataCategories, ", "))
	}
	if len(n.Sensitive) > 0 {
		var types []string
		for _, k := range n.Sensitive {
			types = append(types, t.label(k))
		}
		para(strings.ReplaceAll(t.sensitive, ":types", strings.Join(types, ", ")))
	}
	out.WriteString("</section>")

	w("<section><h3>%s</h3>", e(t.processing))
	for _, a := range n.Activities {
		w("<section><h4>%s</h4><dl>", e(a.Name))
		entry(t.purpose, a.Purpose)
		if len(a.DataCategories) > 0 {
			entry(t.categories, strings.Join(a.DataCategories, ", "))
		}
		if len(a.Sources) > 0 {
			entry(t.sources, strings.Join(a.Sources, ", "))
		}
		if len(a.Recipients) > 0 {
			var names []string
			for _, r := range a.Recipients {
				if r.Role == "" {
					names = append(names, r.Name)
				} else {
					names = append(names, r.Name+" ("+t.label(r.Role)+")")
				}
			}
			entry(t.recipients, strings.Join(names, ", "))
		}
		if a.Retention != "" {
			entry(t.retention, a.Retention)
		}
		out.WriteString("</dl></section>")
	}
	out.WriteString("</section>")

	w("<section><h3>%s</h3>", e(t.thirdParties))
	if len(n.ThirdParties) == 0 {
		para(t.noThirdParties)
	} else {
		if len(n.SharedCategories) > 0 {
			para(strings.ReplaceAll(t.shared, ":categories", strings.Join(n.SharedCategories, ", ")))
		}
		para(strings.ReplaceAll(t.thirdPartiesList, ":names", strings.Join(n.ThirdParties, ", ")))
	}
	out.WriteString("</section>")

	w("<section><h3>%s</h3>", e(t.saleAds))
	if !n.Sells && !n.TargetedAdvertising && !n.Profiling {
		para(t.noSaleAds)
	} else {
		for _, flag := range []struct {
			on   bool
			text string
		}{{n.Sells, t.sells}, {n.TargetedAdvertising, t.targetedAdvertising}, {n.Profiling, t.profiling}} {
			if flag.on {
				para(flag.text)
			}
		}
		para(t.optOutHow)
	}
	out.WriteString("</section>")

	w("<section><h3>%s</h3><ul>", e(t.rights))
	for _, right := range t.rightsList {
		w("<li>%s</li>", e(right))
	}
	w("</ul><p>%s</p><p>%s", e(t.rightsNote), e(t.how))
	if url := cmp.Or(links.Requests, n.Business.RequestsURL); url != "" {
		w(` <a href="%s">%s</a>`, e(url), e(t.requestsLink))
	}
	if n.Business.Contact != "" {
		w(" &middot; %s", e(n.Business.Contact))
	}
	out.WriteString("</p>")
	para(t.appeal)
	para(t.noDiscrimination)
	out.WriteString(PrivacyChoices(ctx, locale, links))
	out.WriteString("</section></article>")
	return out.String(), nil
}
