#!/bin/bash
# Runs once as root when a server boots. Usage: startup.sh <bucket> <version>
set -euo pipefail
BUCKET="$1"; VERSION="$2"; REGION=us-east-1

# 1. Who am I? (shown in responses, so we can see which server answered)
TOKEN=$(curl --max-time 5 -sf -X PUT http://169.254.169.254/latest/api/token -H "X-aws-ec2-metadata-token-ttl-seconds: 300")
INSTANCE_ID=$(curl --max-time 5 -sf -H "X-aws-ec2-metadata-token: $TOKEN" http://169.254.169.254/latest/meta-data/instance-id)

# 2. A user with no login rights, so the app does not run as root
id portfolio 2>/dev/null || useradd --system --no-create-home --shell /sbin/nologin portfolio
mkdir -p /opt/portfolio /var/log/portfolio
chown portfolio:portfolio /var/log/portfolio

# 3. Download the app
cd /opt/portfolio
aws s3 cp "s3://$BUCKET/releases/$VERSION/portfolio" portfolio --region "$REGION"
aws s3 cp "s3://$BUCKET/releases/$VERSION/verify.py" verify.py --region "$REGION"
aws s3 cp "s3://$BUCKET/releases/$VERSION/SHA256SUMS" SHA256SUMS --region "$REGION"
sha256sum --check SHA256SUMS
chmod 755 /opt/portfolio/portfolio

# 4. Settings. No passwords or keys here: the server uses LabRole
cat > /opt/portfolio/app.env <<EOF
PORT=8080
AWS_REGION=$REGION
DYNAMODB_TABLE_NAME=portfolio-app
S3_BUCKET_NAME=$BUCKET
COOKIE_SECURE=true
FAKE_LOGIN=false
APP_ENV=production
INSTANCE_ID=$INSTANCE_ID
EOF

# 5. Run it as a service that restarts if it crashes
cat > /etc/systemd/system/portfolio.service <<'EOF'
[Unit]
Description=Portfolio app
After=network-online.target
Wants=network-online.target

[Service]
User=portfolio
EnvironmentFile=/opt/portfolio/app.env
ExecStart=/opt/portfolio/portfolio
NoNewPrivileges=true
PrivateTmp=true
Restart=always
RestartSec=3
StandardOutput=append:/var/log/portfolio/app.log
StandardError=append:/var/log/portfolio/app.log

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable portfolio
systemctl restart portfolio

# 6. Send the log file to CloudWatch
dnf install -y amazon-cloudwatch-agent
cat > /opt/portfolio/cwagent.json <<'EOF'
{
  "logs": {
    "logs_collected": {
      "files": {
        "collect_list": [
          {
            "file_path": "/var/log/portfolio/app.log",
            "log_group_name": "/portfolio/app",
            "log_stream_name": "{instance_id}"
          }
        ]
      }
    }
  }
}
EOF
/opt/aws/amazon-cloudwatch-agent/bin/amazon-cloudwatch-agent-ctl -a fetch-config -m ec2 -s -c file:/opt/portfolio/cwagent.json

# 7. Fail the rollout if this instance cannot serve the expected UI.
for attempt in {1..20}; do
  if curl -fs --max-time 2 http://127.0.0.1:8080/healthz >/dev/null; then break; fi
  sleep 1
done
if ! python3 verify.py http://127.0.0.1:8080 "$VERSION"; then
  echo '{"level":"ERROR","msg":"startup release verification failed"}' >> /var/log/portfolio/app.log
  exit 1
fi
