package config

import (
	"slices"
	"strings"
	"testing"
)

func TestGetEnvironmentsDefaultsAndNormalization(t *testing.T) {
	t.Setenv("SITE_PREFIX", "catvi-site")
	t.Setenv("domain_name", "https://CatVi.it/")
	t.Setenv("alt_domains", "www.catvi.it, catvi.it,")
	t.Setenv("hosted_zone_id", "Z123")
	e, err := GetEnvironments("prod")
	if err != nil {
		t.Fatal(err)
	}
	if got := e.Domains(); !slices.Equal(got, []string{"catvi.it", "www.catvi.it"}) {
		t.Fatalf("domains %v", got)
	}
	if e.SiteURL() != "https://catvi.it" {
		t.Fatalf("site url %q", e.SiteURL())
	}
	if e.Region != "eu-central-1" || e.PriceClass != "PriceClass_100" || e.Env != "prod" || e.Owner != "catvi" {
		t.Fatalf("defaults %+v", e)
	}
}

func TestGetEnvironmentsRejectsBadValues(t *testing.T) {
	t.Setenv("SITE_PREFIX", "CatVi_site")
	t.Setenv("domain_name", "catvi.it")
	t.Setenv("alt_domains", "")
	t.Setenv("hosted_zone_id", "<zona>")
	_, err := GetEnvironments("prod")
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"SITE_PREFIX", "hosted_zone_id"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
}

func TestWithoutDomainUsesCloudFrontDefault(t *testing.T) {
	t.Setenv("SITE_PREFIX", "")
	t.Setenv("domain_name", "")
	t.Setenv("alt_domains", "")
	t.Setenv("hosted_zone_id", "")
	e, err := GetEnvironments("catvi-site")
	if err != nil {
		t.Fatal(err)
	}
	if e.SitePrefix != "catvi-site" || e.HasDomain() || len(e.Domains()) != 0 || e.SiteURL() != "" {
		t.Fatalf("unexpected %+v", e)
	}
}

func TestAltDomainsNeedDomain(t *testing.T) {
	t.Setenv("SITE_PREFIX", "catvi-site")
	t.Setenv("domain_name", "")
	t.Setenv("alt_domains", "www.catvi.it")
	t.Setenv("hosted_zone_id", "")
	if _, err := GetEnvironments("catvi-site"); err == nil || !strings.Contains(err.Error(), "alt_domains needs domain_name") {
		t.Fatalf("got %v", err)
	}
}

func TestParentZoneChecks(t *testing.T) {
	t.Setenv("SITE_PREFIX", "catvi-site")
	t.Setenv("domain_name", "")
	t.Setenv("alt_domains", "")
	t.Setenv("hosted_zone_id", "")
	t.Setenv("parent_zone_id", "Z1")
	if _, err := GetEnvironments("catvi-site"); err == nil || !strings.Contains(err.Error(), "parent_zone_id needs domain_name") {
		t.Fatalf("got %v", err)
	}
	t.Setenv("domain_name", "catvi.vtechstudio.com")
	t.Setenv("hosted_zone_id", "Z1")
	if _, err := GetEnvironments("catvi-site"); err == nil || !strings.Contains(err.Error(), "must differ") {
		t.Fatalf("got %v", err)
	}
	t.Setenv("hosted_zone_id", "Z2")
	if _, err := GetEnvironments("catvi-site"); err != nil {
		t.Fatal(err)
	}
}
