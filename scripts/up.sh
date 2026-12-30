#!/usr/bin/env bash
# Explicit app deployment, including rollback to an earlier immutable release.
set -euo pipefail
cd "$(dirname "$0")/.."
domain=${1:?Supply the certificate domain}
version=${2:?Supply hello or an uploaded version}
[[ $domain =~ ^[a-z0-9][a-z0-9.-]*[.][a-z]+$ && $version =~ ^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$ ]] || exit 2
export AWS_REGION=us-east-1 AWS_DEFAULT_REGION=us-east-1
cert=$(aws acm list-certificates --certificate-statuses ISSUED --includes keyTypes=RSA_2048,EC_prime256v1 \
  --query "CertificateSummaryList[?DomainName=='$domain'].CertificateArn | [0]" --output text)
[[ $cert == arn:aws:acm:us-east-1:* ]] || { echo "No issued ACM certificate for $domain" >&2; exit 1; }
if [[ $version != hello ]]; then
  account=$(aws sts get-caller-identity --query Account --output text)
  status=$(aws dynamodb describe-table --table-name portfolio-app --query Table.TableStatus --output text)
  [[ $status == ACTIVE ]] || { echo "portfolio-app is not ACTIVE" >&2; exit 1; }
  # Older rollback bundles only list the binary in their checksum file.
  manifest=$(aws s3 cp "s3://portfolio-media-$account/releases/$version/SHA256SUMS" - --only-show-errors)
  grep -Eq '^[a-f0-9]{64}  portfolio$' <<< "$manifest" || { echo "Invalid release manifest" >&2; exit 1; }
  files=(startup.sh portfolio)
  if [[ $manifest == *verify.py* ]]; then files+=(verify.py); fi
  for name in "${files[@]}"; do
    aws s3api head-object --bucket "portfolio-media-$account" --key "releases/$version/$name" >/dev/null
  done
fi
aws cloudformation deploy --stack-name portfolio-app --template-file infra/app.yaml \
  --parameter-overrides CertificateArn="$cert" AppVersion="$version" --no-fail-on-empty-changeset
echo "Point the DNS-only CNAME at:"
aws cloudformation describe-stacks --stack-name portfolio-app \
  --query "Stacks[0].Outputs[?OutputKey=='LoadBalancerDns'].OutputValue" --output text
