package src

import (
	"strings"
	"sync"
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/common/resource"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	"github.com/VincenzoTumbiolo/CatVi/sito/infrastructure/config"
)

// mocks answers the provider calls and records every resource the program creates.
type mocks struct {
	mu        sync.Mutex
	resources map[string]resource.PropertyMap
}

func (m *mocks) NewResource(args pulumi.MockResourceArgs) (string, resource.PropertyMap, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.resources[args.TypeToken+"::"+args.Name] = args.Inputs
	outputs := args.Inputs.Copy()
	switch args.TypeToken {
	case "aws:s3/bucket:Bucket":
		outputs["arn"] = resource.NewStringProperty("arn:aws:s3:::" + args.Inputs["bucket"].StringValue())
		outputs["bucketRegionalDomainName"] = resource.NewStringProperty("bucket.s3.eu-central-1.amazonaws.com")
	case "aws:acm/certificate:Certificate":
		var options []resource.PropertyValue
		for i := 0; i < 2; i++ {
			options = append(options, resource.NewObjectProperty(resource.PropertyMap{
				"resourceRecordName":  resource.NewStringProperty("_x.catvi.it."),
				"resourceRecordType":  resource.NewStringProperty("CNAME"),
				"resourceRecordValue": resource.NewStringProperty("_y.acm-validations.aws."),
			}))
		}
		outputs["domainValidationOptions"] = resource.NewArrayProperty(options)
		outputs["arn"] = resource.NewStringProperty("arn:aws:acm:us-east-1:123:certificate/x")
	case "aws:cloudfront/distribution:Distribution":
		outputs["arn"] = resource.NewStringProperty("arn:aws:cloudfront::123:distribution/E1")
		outputs["domainName"] = resource.NewStringProperty("d1.cloudfront.net")
		outputs["hostedZoneId"] = resource.NewStringProperty("Z2FDTNDATAQYW2")
	}
	return args.Name + "-id", outputs, nil
}

func (m *mocks) Call(args pulumi.MockCallArgs) (resource.PropertyMap, error) {
	switch args.Token {
	case "aws:index/getCallerIdentity:getCallerIdentity":
		return resource.PropertyMap{"accountId": resource.NewStringProperty("123456789012")}, nil
	case "aws:route53/getZone:getZone":
		switch args.Args["zoneId"].StringValue() {
		case "ZPARENT":
			return resource.PropertyMap{"name": resource.NewStringProperty("vtechstudio.com.")}, nil
		case "ZSUB":
			return resource.PropertyMap{
				"name":        resource.NewStringProperty("catvi.vtechstudio.com."),
				"nameServers": resource.NewArrayProperty([]resource.PropertyValue{resource.NewStringProperty("ns-1.awsdns-01.com."), resource.NewStringProperty("ns-2.awsdns-02.net.")}),
			}, nil
		}
		return resource.PropertyMap{"name": resource.NewStringProperty("catvi.it.")}, nil
	}
	return args.Args, nil
}

func run(t *testing.T) *mocks {
	t.Helper()
	env, err := config.GetEnvironments("catvi-site")
	if err != nil {
		t.Fatal(err)
	}
	m := &mocks{resources: map[string]resource.PropertyMap{}}
	err = pulumi.RunErr(func(ctx *pulumi.Context) error { return Infrastructure(ctx, env) },
		pulumi.WithMocks("catvi-site", "catvi-site", m))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestInfrastructure(t *testing.T) {
	t.Setenv("SITE_PREFIX", "catvi-site")
	t.Setenv("domain_name", "catvi.it")
	t.Setenv("alt_domains", "www.catvi.it")
	t.Setenv("hosted_zone_id", "Z123")
	m := run(t)

	bucket := m.resources["aws:s3/bucket:Bucket::catvi-site-bucket"]
	if bucket == nil || bucket["bucket"].StringValue() != "catvi-site-123456789012" {
		t.Fatalf("bucket %v", bucket)
	}
	dist := m.resources["aws:cloudfront/distribution:Distribution::catvi-site-cdn"]
	if dist == nil {
		t.Fatal("no distribution")
	}
	if n := len(dist["aliases"].ArrayValue()); n != 2 {
		t.Fatalf("aliases %d", n)
	}
	if n := len(dist["origins"].ArrayValue()); n != 1 {
		t.Fatalf("origins %d, want only the bucket", n)
	}
	records := 0
	for key := range m.resources {
		if strings.HasPrefix(key, "aws:route53/record:Record::catvi-site-alias-") {
			records++
		}
	}
	if records != 4 {
		t.Fatalf("alias records %d, want 4 (A+AAAA for 2 domains)", records)
	}
}

func TestInfrastructureWithoutDomain(t *testing.T) {
	t.Setenv("SITE_PREFIX", "catvi-site")
	t.Setenv("domain_name", "")
	t.Setenv("alt_domains", "")
	t.Setenv("hosted_zone_id", "")
	m := run(t)
	for key := range m.resources {
		if strings.HasPrefix(key, "aws:acm/") || strings.HasPrefix(key, "aws:route53/record") {
			t.Errorf("no certificate or DNS record expected without a domain, got %s", key)
		}
	}
	dist := m.resources["aws:cloudfront/distribution:Distribution::catvi-site-cdn"]
	if dist == nil {
		t.Fatal("no distribution")
	}
	if aliases, ok := dist["aliases"]; ok && aliases.IsArray() && len(aliases.ArrayValue()) > 0 {
		t.Fatalf("aliases %v", aliases)
	}
	if !dist["viewerCertificate"].ObjectValue()["cloudfrontDefaultCertificate"].BoolValue() {
		t.Fatalf("viewer certificate %v", dist["viewerCertificate"])
	}
}

func TestInfrastructureDelegatesSubdomainZone(t *testing.T) {
	t.Setenv("SITE_PREFIX", "catvi-site")
	t.Setenv("domain_name", "catvi.vtechstudio.com")
	t.Setenv("alt_domains", "")
	t.Setenv("hosted_zone_id", "ZSUB")
	t.Setenv("parent_zone_id", "ZPARENT")
	m := run(t)
	ns := m.resources["aws:route53/record:Record::catvi-site-delegation"]
	if ns == nil {
		t.Fatal("no delegation record")
	}
	if ns["zoneId"].StringValue() != "ZPARENT" || ns["name"].StringValue() != "catvi.vtechstudio.com" || ns["type"].StringValue() != "NS" {
		t.Fatalf("delegation %v", ns)
	}
	if n := len(ns["records"].ArrayValue()); n != 2 {
		t.Fatalf("name servers %d", n)
	}
}

func TestInfrastructureWithoutParentZoneHasNoDelegation(t *testing.T) {
	t.Setenv("SITE_PREFIX", "catvi-site")
	t.Setenv("domain_name", "catvi.it")
	t.Setenv("alt_domains", "")
	t.Setenv("hosted_zone_id", "Z123")
	t.Setenv("parent_zone_id", "")
	m := run(t)
	if m.resources["aws:route53/record:Record::catvi-site-delegation"] != nil {
		t.Fatal("unexpected delegation record")
	}
}
