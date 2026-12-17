#!/usr/bin/env bash
# Loads the site's deployment settings from the PROD_ENV_FILE_EU_CENTRAL_1 secret (KEY=VALUE lines),
# masks the non-public values, exports every key for Pulumi and writes the outputs the workflow
# needs. The site has no secrets: the env file only holds domains and AWS identifiers.
set -euo pipefail

ENVIRONMENT_FILE="${ENVIRONMENT_FILE:-${PRODUCTION_ENV:-}}"
if [[ -z "$ENVIRONMENT_FILE" ]]; then
  echo "::error title=Deploy configuration missing::The PROD_ENV_FILE_EU_CENTRAL_1 repository secret is empty or not readable by this run (Dependabot and fork PRs cannot read secrets). Nothing was deployed. Set it from deployConfiguration/sito (README)."
  exit 1
fi

# Public anyway (URLs, resource names): readable in the logs. Everything else (account ids,
# role ARN, hosted zone) is masked.
public_keys=" AWS_DEPLOY_REGION env SITE_PREFIX owner domain_name alt_domains price_class "

line_no=0
while IFS= read -r line || [[ -n "$line" ]]; do
  line_no=$((line_no + 1))
  line="${line%$'\r'}"
  [[ "$line" =~ ^[[:space:]]*$ || "$line" =~ ^[[:space:]]*# ]] && continue
  if [[ "$line" != *=* ]]; then
    echo "::error title=Deploy configuration invalid::Line $line_no of PROD_ENV_FILE_EU_CENTRAL_1 is not KEY=VALUE (or a # comment)."
    exit 1
  fi
  key="${line%%=*}"
  value="${line#*=}"
  if [[ ! "$key" =~ ^[A-Za-z_][A-Za-z0-9_]*$ || "$key" == GITHUB_* || "$key" == RUNNER_* ]]; then
    echo "::error title=Deploy configuration invalid::Line $line_no has an invalid key name (letters, digits and _ only; GITHUB_* and RUNNER_* are reserved)."
    exit 1
  fi
  if [[ "$value" =~ ^\"(.*)\"$ || "$value" =~ ^\'(.*)\'$ ]]; then
    value="${BASH_REMATCH[1]}"
  fi
  if [[ "$value" == *"<"*">"* ]]; then
    echo "::error title=Deploy configuration incomplete::$key (line $line_no) still holds a <placeholder>. Fill it in deployConfiguration/sito and update the secret."
    exit 1
  fi
  if [[ ${#value} -ge 4 && "$public_keys" != *" $key "* ]]; then
    printf '::add-mask::%s\n' "${value//%/%25}"
  fi
  printf -v "cfg_$key" '%s' "$value"
  printf '%s=%s\n' "$key" "$value" >> "$GITHUB_ENV"
done <<< "$ENVIRONMENT_FILE"

missing=""
for key in DEPLOYER_ROLE_ARN AWS_DEPLOY_REGION SITE_PREFIX; do
  v="cfg_$key"; [[ -n "${!v:-}" ]] || missing+=" $key"
done
# Custom domain optional: without it the site answers on the CloudFront default domain.
if [[ -n "${cfg_domain_name:-}" && -z "${cfg_hosted_zone_id:-}" ]]; then
  missing+=" hosted_zone_id"
fi
if [[ -n "$missing" ]]; then
  echo "::error title=Deploy configuration incomplete::PROD_ENV_FILE_EU_CENTRAL_1 lacks:$missing. Nothing was deployed."
  exit 1
fi
echo "Deploy configuration loaded: stack organization/catvi-site/${cfg_SITE_PREFIX}, region ${cfg_AWS_DEPLOY_REGION}, ${cfg_domain_name:-CloudFront default domain}"

{
  printf 'role_arn=%s\n' "${cfg_DEPLOYER_ROLE_ARN}"
  printf 'aws_region=%s\n' "${cfg_AWS_DEPLOY_REGION}"
  printf 'stack_name=organization/catvi-site/%s\n' "${cfg_SITE_PREFIX}"
} >> "$GITHUB_OUTPUT"
