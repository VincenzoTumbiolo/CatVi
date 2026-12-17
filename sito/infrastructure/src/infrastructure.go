// Package src composes the CatVi site's infrastructure: static hosting only (bucket, certificate,
// CloudFront, DNS).
package src

import (
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	"github.com/VincenzoTumbiolo/CatVi/sito/infrastructure/config"
	"github.com/VincenzoTumbiolo/CatVi/sito/infrastructure/src/site"
)

// Infrastructure creates the site resources and exports the outputs used by the pipeline.
func Infrastructure(ctx *pulumi.Context, env config.Environments) error {
	identity, err := aws.GetCallerIdentity(ctx, nil)
	if err != nil {
		return err
	}
	m := site.NewModule(ctx, env, identity.AccountId)
	if err := m.CheckHostedZone(); err != nil {
		return err
	}
	hosting, err := m.SetupHosting()
	if err != nil {
		return err
	}

	siteURL := pulumi.Sprintf("https://%s", hosting.Distribution.DomainName)
	if env.HasDomain() {
		siteURL = pulumi.Sprintf("%s", env.SiteURL())
	}
	ctx.Export("siteUrl", siteURL)
	ctx.Export("frontendBucketName", hosting.Bucket.Bucket)
	ctx.Export("frontendDistributionId", hosting.Distribution.ID())
	ctx.Export("frontendDistributionDomain", hosting.Distribution.DomainName)
	return nil
}
