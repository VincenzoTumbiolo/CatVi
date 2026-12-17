// Package site builds the hosting of the CatVi website: private S3 bucket, CloudFront, ACM
// certificate and Route 53 aliases.
package site

import (
	"fmt"
	"strings"

	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/route53"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	"github.com/VincenzoTumbiolo/CatVi/sito/infrastructure/config"
)

// Module carries the stack context, settings and common tags.
type Module struct {
	Ctx     *pulumi.Context
	Env     config.Environments
	Account string
	Tags    pulumi.StringMap
}

// NewModule wraps the stack context with the common tags (site, stack, owner).
func NewModule(ctx *pulumi.Context, env config.Environments, account string) *Module {
	return &Module{
		Ctx: ctx, Env: env, Account: account,
		Tags: pulumi.StringMap{
			"project": pulumi.String("catvi-site"),
			"site":    pulumi.String(env.SitePrefix),
			"stack":   pulumi.String(env.Env),
			"owner":   pulumi.String(env.Owner),
		},
	}
}

// Name returns <SITE_PREFIX>-<suffix>.
func (m *Module) Name(suffix string) string { return m.Env.SitePrefix + "-" + suffix }

// BucketName is the globally unique bucket name: <SITE_PREFIX>-<account id>.
func (m *Module) BucketName() string { return m.Env.SitePrefix + "-" + m.Account }

// CheckHostedZone stops the deploy when hosted_zone_id does not contain every site domain:
// Route 53 would accept the records with the zone name appended and the certificate would
// never validate.
func (m *Module) CheckHostedZone() error {
	if !m.Env.HasDomain() {
		return nil
	}
	zone, err := route53.LookupZone(m.Ctx, &route53.LookupZoneArgs{ZoneId: &m.Env.HostedZoneID})
	if err != nil {
		return fmt.Errorf("hosted zone %s: %w", m.Env.HostedZoneID, err)
	}
	return checkZone(strings.TrimSuffix(strings.ToLower(zone.Name), "."), m.Env.Domains())
}

// Delegation writes the NS record of the site zone in the parent zone (parent_zone_id), so a
// subdomain zone such as catvi.vtechstudio.com answers. Nil without parent_zone_id.
func (m *Module) Delegation() (*route53.Record, error) {
	if m.Env.ParentZoneID == "" {
		return nil, nil
	}
	zone, err := route53.LookupZone(m.Ctx, &route53.LookupZoneArgs{ZoneId: &m.Env.HostedZoneID})
	if err != nil {
		return nil, fmt.Errorf("hosted zone %s: %w", m.Env.HostedZoneID, err)
	}
	parent, err := route53.LookupZone(m.Ctx, &route53.LookupZoneArgs{ZoneId: &m.Env.ParentZoneID})
	if err != nil {
		return nil, fmt.Errorf("parent zone %s: %w", m.Env.ParentZoneID, err)
	}
	name := strings.TrimSuffix(strings.ToLower(zone.Name), ".")
	parentName := strings.TrimSuffix(strings.ToLower(parent.Name), ".")
	if !strings.HasSuffix(name, "."+parentName) {
		return nil, fmt.Errorf("zone %s is not a subdomain of the parent zone %s", name, parentName)
	}
	return route53.NewRecord(m.Ctx, m.Name("delegation"), &route53.RecordArgs{
		ZoneId: pulumi.String(m.Env.ParentZoneID), Name: pulumi.String(name), Type: pulumi.String("NS"),
		Ttl: pulumi.Int(300), Records: pulumi.ToStringArray(zone.NameServers),
	})
}

func checkZone(zone string, domains []string) error {
	for _, d := range domains {
		if d != zone && !strings.HasSuffix(d, "."+zone) {
			return fmt.Errorf("domain %s is not inside the hosted zone %s: use the zone that contains it", d, zone)
		}
	}
	return nil
}
