package site

import (
	"fmt"

	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/acm"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/cloudfront"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/route53"
	"github.com/pulumi/pulumi-aws/sdk/v7/go/aws/s3"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

// AWS managed CloudFront policies.
const (
	cachingOptimized = "658327ea-f89d-4fab-a63d-7e88639e58f6"
)

// spaRouter serves index.html for app routes (no file extension); the Vue router shows the page
// or its own "not found" view.
const spaRouter = `function handler(event) {
  var request = event.request;
  var last = request.uri.split('/').pop();
  if (last.indexOf('.') === -1) { request.uri = '/index.html'; }
  return request;
}`

// Hosting is the site's bucket and distribution.
type Hosting struct {
	Bucket       *s3.Bucket
	Distribution *cloudfront.Distribution
}

// SetupHosting creates the whole hosting of the site.
func (m *Module) SetupHosting() (*Hosting, error) {
	ctx := m.Ctx
	bucket, err := m.privateBucket()
	if err != nil {
		return nil, err
	}
	oac, err := cloudfront.NewOriginAccessControl(ctx, m.Name("oac"), &cloudfront.OriginAccessControlArgs{
		Name: pulumi.String(m.Name("oac")), OriginAccessControlOriginType: pulumi.String("s3"),
		SigningBehavior: pulumi.String("always"), SigningProtocol: pulumi.String("sigv4"),
	})
	if err != nil {
		return nil, err
	}
	router, err := cloudfront.NewFunction(ctx, m.Name("spa"), &cloudfront.FunctionArgs{
		Name: pulumi.String(m.Name("spa")), Runtime: pulumi.String("cloudfront-js-2.0"),
		Comment: pulumi.String("SPA routing"), Code: pulumi.String(spaRouter), Publish: pulumi.Bool(true),
	})
	if err != nil {
		return nil, err
	}
	headers, err := m.securityHeaders()
	if err != nil {
		return nil, err
	}
	delegation, err := m.Delegation()
	if err != nil {
		return nil, err
	}
	viewerCert, err := m.viewerCertificate(delegation)
	if err != nil {
		return nil, err
	}
	distribution, err := cloudfront.NewDistribution(ctx, m.Name("cdn"), &cloudfront.DistributionArgs{
		Enabled: pulumi.Bool(true), IsIpv6Enabled: pulumi.Bool(true), HttpVersion: pulumi.String("http2and3"),
		Comment:           pulumi.Sprintf("%s: sito di CatVi", m.Env.SitePrefix),
		DefaultRootObject: pulumi.String("index.html"),
		Aliases:           pulumi.ToStringArray(m.Env.Domains()),
		Origins: cloudfront.DistributionOriginArray{
			&cloudfront.DistributionOriginArgs{OriginId: pulumi.String("site"), DomainName: bucket.BucketRegionalDomainName, OriginAccessControlId: oac.ID()},
		},
		DefaultCacheBehavior: &cloudfront.DistributionDefaultCacheBehaviorArgs{
			TargetOriginId: pulumi.String("site"), ViewerProtocolPolicy: pulumi.String("redirect-to-https"), Compress: pulumi.Bool(true),
			AllowedMethods: pulumi.ToStringArray([]string{"GET", "HEAD"}), CachedMethods: pulumi.ToStringArray([]string{"GET", "HEAD"}),
			CachePolicyId: pulumi.String(cachingOptimized), ResponseHeadersPolicyId: headers.ID(),
			FunctionAssociations: cloudfront.DistributionDefaultCacheBehaviorFunctionAssociationArray{
				&cloudfront.DistributionDefaultCacheBehaviorFunctionAssociationArgs{EventType: pulumi.String("viewer-request"), FunctionArn: router.Arn},
			},
		},
		Restrictions: &cloudfront.DistributionRestrictionsArgs{
			GeoRestriction: &cloudfront.DistributionRestrictionsGeoRestrictionArgs{RestrictionType: pulumi.String("none")},
		},
		ViewerCertificate: viewerCert,
		PriceClass:        pulumi.String(m.Env.PriceClass),
		Tags:              m.Tags,
	})
	if err != nil {
		return nil, fmt.Errorf("create CloudFront distribution: %w", err)
	}
	if err := m.allowCloudFront(bucket, distribution); err != nil {
		return nil, err
	}
	if err := m.aliases(distribution); err != nil {
		return nil, err
	}
	return &Hosting{Bucket: bucket, Distribution: distribution}, nil
}

// privateBucket holds the built site: public access blocked, owner-enforced objects, SSE-S3,
// versioning (rollback of a bad upload).
func (m *Module) privateBucket() (*s3.Bucket, error) {
	ctx := m.Ctx
	bucket, err := s3.NewBucket(ctx, m.Name("bucket"), &s3.BucketArgs{Bucket: pulumi.String(m.BucketName()), Tags: m.Tags})
	if err != nil {
		return nil, fmt.Errorf("create site bucket: %w", err)
	}
	if _, err := s3.NewBucketPublicAccessBlock(ctx, m.Name("bucket-pab"), &s3.BucketPublicAccessBlockArgs{
		Bucket: bucket.ID(), BlockPublicAcls: pulumi.Bool(true), BlockPublicPolicy: pulumi.Bool(true),
		IgnorePublicAcls: pulumi.Bool(true), RestrictPublicBuckets: pulumi.Bool(true),
	}); err != nil {
		return nil, err
	}
	if _, err := s3.NewBucketOwnershipControls(ctx, m.Name("bucket-ownership"), &s3.BucketOwnershipControlsArgs{
		Bucket: bucket.ID(), Rule: &s3.BucketOwnershipControlsRuleArgs{ObjectOwnership: pulumi.String("BucketOwnerEnforced")},
	}); err != nil {
		return nil, err
	}
	if _, err := s3.NewBucketServerSideEncryptionConfiguration(ctx, m.Name("bucket-sse"), &s3.BucketServerSideEncryptionConfigurationArgs{
		Bucket: bucket.ID(),
		Rules: s3.BucketServerSideEncryptionConfigurationRuleArray{&s3.BucketServerSideEncryptionConfigurationRuleArgs{
			ApplyServerSideEncryptionByDefault: &s3.BucketServerSideEncryptionConfigurationRuleApplyServerSideEncryptionByDefaultArgs{
				SseAlgorithm: pulumi.String("AES256"),
			},
		}},
	}); err != nil {
		return nil, err
	}
	if _, err := s3.NewBucketVersioning(ctx, m.Name("bucket-versioning"), &s3.BucketVersioningArgs{
		Bucket:                  bucket.ID(),
		VersioningConfiguration: &s3.BucketVersioningVersioningConfigurationArgs{Status: pulumi.String("Enabled")},
	}); err != nil {
		return nil, err
	}
	// Old versions are only for a quick rollback: drop them after 30 days.
	if _, err := s3.NewBucketLifecycleConfiguration(ctx, m.Name("bucket-lifecycle"), &s3.BucketLifecycleConfigurationArgs{
		Bucket: bucket.ID(),
		Rules: s3.BucketLifecycleConfigurationRuleArray{&s3.BucketLifecycleConfigurationRuleArgs{
			Id: pulumi.String("expire-old-versions"), Status: pulumi.String("Enabled"),
			Filter:                      &s3.BucketLifecycleConfigurationRuleFilterArgs{Prefix: pulumi.String("")},
			NoncurrentVersionExpiration: &s3.BucketLifecycleConfigurationRuleNoncurrentVersionExpirationArgs{NoncurrentDays: pulumi.Int(30)},
		}},
	}); err != nil {
		return nil, err
	}
	return bucket, nil
}

// viewerCertificate is the ACM certificate of the custom domain, or CloudFront's default certificate
// (*.cloudfront.net) when the site has no domain yet.
func (m *Module) viewerCertificate(delegation *route53.Record) (*cloudfront.DistributionViewerCertificateArgs, error) {
	if !m.Env.HasDomain() {
		return &cloudfront.DistributionViewerCertificateArgs{CloudfrontDefaultCertificate: pulumi.Bool(true)}, nil
	}
	cert, err := m.certificate(delegation)
	if err != nil {
		return nil, err
	}
	return &cloudfront.DistributionViewerCertificateArgs{
		AcmCertificateArn: cert, SslSupportMethod: pulumi.String("sni-only"), MinimumProtocolVersion: pulumi.String("TLSv1.2_2021"),
	}, nil
}

// certificate requests the CloudFront certificate in us-east-1, validated through Route 53. The
// validation waits for the zone delegation, if any: ACM can only read the zone once it answers.
func (m *Module) certificate(delegation *route53.Record) (pulumi.StringInput, error) {
	ctx := m.Ctx
	useast, err := aws.NewProvider(ctx, m.Name("us-east-1"), &aws.ProviderArgs{Region: pulumi.String("us-east-1")})
	if err != nil {
		return nil, err
	}
	domains := m.Env.Domains()
	cert, err := acm.NewCertificate(ctx, m.Name("cert"), &acm.CertificateArgs{
		DomainName: pulumi.String(domains[0]), SubjectAlternativeNames: pulumi.ToStringArray(domains[1:]),
		ValidationMethod: pulumi.String("DNS"), Tags: m.Tags,
	}, pulumi.Provider(useast))
	if err != nil {
		return nil, err
	}
	var fqdns pulumi.StringArray
	for i := range domains {
		option := cert.DomainValidationOptions.Index(pulumi.Int(i))
		record, err := route53.NewRecord(ctx, m.Name(fmt.Sprintf("cert-validation-%d", i)), &route53.RecordArgs{
			ZoneId: pulumi.String(m.Env.HostedZoneID), Name: option.ResourceRecordName().Elem(), Type: option.ResourceRecordType().Elem(),
			Records: pulumi.StringArray{option.ResourceRecordValue().Elem()}, Ttl: pulumi.Int(300), AllowOverwrite: pulumi.Bool(true),
		})
		if err != nil {
			return nil, err
		}
		fqdns = append(fqdns, record.Fqdn)
	}
	opts := []pulumi.ResourceOption{pulumi.Provider(useast)}
	if delegation != nil {
		opts = append(opts, pulumi.DependsOn([]pulumi.Resource{delegation}))
	}
	validation, err := acm.NewCertificateValidation(ctx, m.Name("cert-validation"), &acm.CertificateValidationArgs{
		CertificateArn: cert.Arn, ValidationRecordFqdns: fqdns,
	}, opts...)
	if err != nil {
		return nil, err
	}
	return validation.CertificateArn, nil
}

// aliases points every site domain (A and AAAA) to the distribution.
func (m *Module) aliases(distribution *cloudfront.Distribution) error {
	for _, domain := range m.Env.Domains() {
		for _, recordType := range []string{"A", "AAAA"} {
			if _, err := route53.NewRecord(m.Ctx, m.Name("alias-"+domain+"-"+recordType), &route53.RecordArgs{
				ZoneId: pulumi.String(m.Env.HostedZoneID), Name: pulumi.String(domain), Type: pulumi.String(recordType),
				Aliases: route53.RecordAliasArray{&route53.RecordAliasArgs{
					Name: distribution.DomainName, ZoneId: distribution.HostedZoneId, EvaluateTargetHealth: pulumi.Bool(false),
				}},
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

// allowCloudFront lets only this distribution read the bucket, over TLS only.
func (m *Module) allowCloudFront(bucket *s3.Bucket, distribution *cloudfront.Distribution) error {
	_, err := s3.NewBucketPolicy(m.Ctx, m.Name("bucket-policy"), &s3.BucketPolicyArgs{
		Bucket: bucket.ID(),
		Policy: pulumi.Sprintf(`{"Version":"2012-10-17","Statement":[{"Sid":"CloudFrontRead","Effect":"Allow",`+
			`"Principal":{"Service":"cloudfront.amazonaws.com"},"Action":"s3:GetObject","Resource":"%s/*",`+
			`"Condition":{"StringEquals":{"AWS:SourceArn":"%s"}}},{"Sid":"DenyInsecureTransport","Effect":"Deny","Principal":"*",`+
			`"Action":"s3:*","Resource":["%s","%s/*"],"Condition":{"Bool":{"aws:SecureTransport":"false"}}}]}`,
			bucket.Arn, distribution.Arn, bucket.Arn, bucket.Arn),
	})
	return err
}

// securityHeaders: HSTS, CSP (everything from the site itself), frame and referrer policies.
func (m *Module) securityHeaders() (*cloudfront.ResponseHeadersPolicy, error) {
	csp := "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; " +
		"connect-src 'self'; font-src 'self'; manifest-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"
	return cloudfront.NewResponseHeadersPolicy(m.Ctx, m.Name("security-headers"), &cloudfront.ResponseHeadersPolicyArgs{
		Name: pulumi.String(m.Name("security-headers")),
		SecurityHeadersConfig: &cloudfront.ResponseHeadersPolicySecurityHeadersConfigArgs{
			StrictTransportSecurity: &cloudfront.ResponseHeadersPolicySecurityHeadersConfigStrictTransportSecurityArgs{
				AccessControlMaxAgeSec: pulumi.Int(63072000), IncludeSubdomains: pulumi.Bool(true), Preload: pulumi.Bool(true), Override: pulumi.Bool(true),
			},
			ContentSecurityPolicy: &cloudfront.ResponseHeadersPolicySecurityHeadersConfigContentSecurityPolicyArgs{
				ContentSecurityPolicy: pulumi.String(csp), Override: pulumi.Bool(true),
			},
			ContentTypeOptions: &cloudfront.ResponseHeadersPolicySecurityHeadersConfigContentTypeOptionsArgs{Override: pulumi.Bool(true)},
			FrameOptions: &cloudfront.ResponseHeadersPolicySecurityHeadersConfigFrameOptionsArgs{
				FrameOption: pulumi.String("DENY"), Override: pulumi.Bool(true),
			},
			ReferrerPolicy: &cloudfront.ResponseHeadersPolicySecurityHeadersConfigReferrerPolicyArgs{
				ReferrerPolicy: pulumi.String("strict-origin-when-cross-origin"), Override: pulumi.Bool(true),
			},
		},
	})
}
