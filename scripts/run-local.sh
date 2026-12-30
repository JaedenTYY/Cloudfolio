#!/usr/bin/env bash
# Run the embedded application with disposable DynamoDB and S3 emulators.
set -euo pipefail
cd "$(dirname "$0")/.."

docker info >/dev/null 2>&1 || { echo 'Start Docker first.' >&2; exit 1; }
if curl -fsS --max-time 2 http://127.0.0.1:18080/healthz >/dev/null 2>&1; then
  echo 'A server is already running at http://127.0.0.1:18080' >&2
  exit 1
fi
if [[ ! -x bin/local-moto/bin/moto_server ]]; then
  python3 -m venv bin/local-moto
  bin/local-moto/bin/python -m pip install -q 'moto[server]==5.2.7'
fi
make build

export APP_ENV=development PORT=18080 FAKE_LOGIN=false COOKIE_SECURE=false
export AWS_REGION=us-east-1 AWS_EC2_METADATA_DISABLED=true AWS_SESSION_TOKEN=''
export AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY
AWS_ACCESS_KEY_ID=$(openssl rand -hex 12)
AWS_SECRET_ACCESS_KEY=$(openssl rand -hex 24)
export AWS_IGNORE_CONFIGURED_ENDPOINT_URLS=false
export AWS_ENDPOINT_URL_S3=http://127.0.0.1:18091 S3_BUCKET_NAME=cloudfolio-assets-dev
export DYNAMODB_ENDPOINT=http://127.0.0.1:18000 DYNAMODB_TABLE_NAME=cloudfolio-dev

db=$(docker run --rm -d --name cloudfolio-demo-db -p 127.0.0.1:18000:8000 \
  amazon/dynamodb-local -jar DynamoDBLocal.jar -sharedDb -inMemory)
cleanup() {
  if [[ -n ${moto:-} ]]; then kill "$moto" 2>/dev/null || true; fi
  docker stop "$db" >/dev/null
}
trap cleanup EXIT
bin/local-moto/bin/moto_server -H 127.0.0.1 -p 18091 &
moto=$!
for attempt in {1..20}; do
  kill -0 "$moto"
  if curl -s --max-time 2 "$DYNAMODB_ENDPOINT" >/dev/null &&
    curl -fs --max-time 2 "$AWS_ENDPOINT_URL_S3" >/dev/null; then break; fi
  sleep 1
done
kill -0 "$moto"
curl --max-time 5 -fsS -X PUT "$AWS_ENDPOINT_URL_S3/$S3_BUCKET_NAME" >/dev/null
./bin/cloudfolio -init-local-db
echo 'Open http://127.0.0.1:18080 (Ctrl+C stops the app and discards test data)'
./bin/cloudfolio
