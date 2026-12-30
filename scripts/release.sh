#!/usr/bin/env bash
# Build locally by default. Publishing requires an explicit second argument.
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:?Supply a unique version such as v1}
[[ $version =~ ^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$ && $version != hello && $version != local ]] || exit 2
[[ $# == 1 || ( $# == 2 && $2 == --upload ) ]] || exit 2
make build-linux RELEASE_NAME="$version"
out="bin/releases/$version"
mkdir -p "$out"
cp bin/cloudfolio-linux-amd64 "$out/portfolio"
cp scripts/startup.sh scripts/verify.py "$out/"
(cd "$out" && shasum -a 256 portfolio verify.py > SHA256SUMS && shasum -a 256 -c SHA256SUMS)
echo "Built $out"
if [[ $# == 1 ]]; then exit 0; fi
export AWS_REGION=us-east-1 AWS_DEFAULT_REGION=us-east-1
account=$(aws sts get-caller-identity --query Account --output text)
bucket="portfolio-media-$account"
# Publish the boot script last. Never overwrite a previously released version.
for name in portfolio verify.py SHA256SUMS startup.sh; do
  aws s3api put-object --bucket "$bucket" --key "releases/$version/$name" \
    --if-none-match '*' --body "$out/$name"
done
