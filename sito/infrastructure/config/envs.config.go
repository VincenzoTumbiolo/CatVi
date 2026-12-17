// Package config reads the deployment settings of the CatVi site. Values come from environment
// variables (the pipeline loads them from the PROD_ENV_FILE_EU_CENTRAL_1 secret), defaults from the
// struct tags. The site has no secrets: everything here is a public setting or an AWS identifier.
package config

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"strings"
)

// Environments holds the deployment settings of the site.
type Environments struct {
	// General: SitePrefix names every resource (e.g. catvi-site → catvi-site-cdn) and the Pulumi stack.
	Env        string `env:"env" default:"prod"`
	SitePrefix string `env:"SITE_PREFIX"`
	Region     string `env:"AWS_DEPLOY_REGION" default:"eu-central-1"`
	Owner      string `env:"owner" default:"catvi"`

	// Domain of the site: main name, comma-separated aliases (e.g. www.), Route 53 hosted zone. All
	// optional: without domain_name the site answers on the CloudFront default domain
	// (dxxxx.cloudfront.net) with CloudFront's certificate, and no ACM or Route 53 resource exists.
	DomainName   string `env:"domain_name"`
	AltDomains   string `env:"alt_domains"`
	HostedZoneID string `env:"hosted_zone_id"`

	// Zone of the parent domain when hosted_zone_id is a subdomain zone in the same account (e.g.
	// catvi.vtechstudio.com under vtechstudio.com): the stack writes the NS delegation there.
	// Empty for a domain with its own registrar delegation.
	ParentZoneID string `env:"parent_zone_id"`

	// CloudFront edge locations: PriceClass_100 (Europe and North America) is the cheapest.
	PriceClass string `env:"price_class" default:"PriceClass_100"`
}

// GetEnvironments loads and validates the settings; SITE_PREFIX defaults to the stack name.
func GetEnvironments(stack string) (Environments, error) {
	var e Environments
	v := reflect.ValueOf(&e).Elem()
	for i := 0; i < v.NumField(); i++ {
		field := v.Type().Field(i)
		raw, ok := os.LookupEnv(field.Tag.Get("env"))
		if !ok || strings.TrimSpace(raw) == "" {
			raw = field.Tag.Get("default")
		}
		v.Field(i).SetString(strings.TrimSpace(raw))
	}
	if e.SitePrefix == "" {
		e.SitePrefix = stack
	}
	e.DomainName = normalize(e.DomainName)
	return e, e.validate()
}

var (
	domainPattern = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,}$`)
	prefixPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,30}[a-z0-9]$`)
)

func (e Environments) validate() error {
	var errs []error
	if e.SitePrefix == "" || strings.Contains(e.SitePrefix, "<") {
		errs = append(errs, errors.New("config SITE_PREFIX is required"))
	} else if !prefixPattern.MatchString(e.SitePrefix) {
		errs = append(errs, fmt.Errorf("config SITE_PREFIX %q: lowercase letters, digits and dashes (3-32 characters)", e.SitePrefix))
	}
	if e.HasDomain() {
		if e.HostedZoneID == "" || strings.Contains(e.HostedZoneID, "<") {
			errs = append(errs, errors.New("config hosted_zone_id is required with domain_name"))
		}
	} else {
		if e.AltDomains != "" {
			errs = append(errs, errors.New("config alt_domains needs domain_name"))
		}
		if e.ParentZoneID != "" {
			errs = append(errs, errors.New("config parent_zone_id needs domain_name"))
		}
	}
	if e.ParentZoneID != "" && e.ParentZoneID == e.HostedZoneID {
		errs = append(errs, errors.New("config parent_zone_id must differ from hosted_zone_id"))
	}
	for _, d := range e.Domains() {
		if !domainPattern.MatchString(d) {
			errs = append(errs, fmt.Errorf("config: %q is not a valid domain name", d))
		}
	}
	return errors.Join(errs...)
}

// normalize lowercases a domain and drops scheme, path and trailing dot.
func normalize(d string) string {
	d = strings.ToLower(strings.TrimSpace(d))
	d = strings.TrimPrefix(strings.TrimPrefix(d, "https://"), "http://")
	if i := strings.IndexByte(d, '/'); i >= 0 {
		d = d[:i]
	}
	return strings.TrimSuffix(d, ".")
}

// HasDomain reports a custom domain; without it the site uses the CloudFront default domain.
func (e Environments) HasDomain() bool { return e.DomainName != "" }

// Domains served by the distribution: domain_name first, then alt_domains (none without a domain).
func (e Environments) Domains() []string {
	if !e.HasDomain() {
		return nil
	}
	out := []string{e.DomainName}
	for _, d := range strings.Split(e.AltDomains, ",") {
		if d = normalize(d); d != "" && d != e.DomainName {
			out = append(out, d)
		}
	}
	return out
}

// SiteURL is the public origin of the site on its custom domain ("" without one: see the
// siteUrl stack output, built from the distribution's domain).
func (e Environments) SiteURL() string {
	if !e.HasDomain() {
		return ""
	}
	return "https://" + e.DomainName
}
