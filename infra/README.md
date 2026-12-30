# CloudFolio Infrastructure (`infra/`)

This directory holds Infrastructure as Code (IaC) templates and parameter examples for deploying CloudFolio on **AWS Academy Learner Lab** using **AWS CloudFormation**.

> **Important:** No AWS resources are provisioned during repository initialization. The templates passed offline validation. Deployment and live verification are pending.

## AWS Academy Learner Lab Constraints

All CloudFormation stacks in this directory must strictly adhere to the following environment and budget constraints:

| Constraint | Requirement |
| --- | --- |
| AWS Region | `us-east-1` |
| Compute | EC2 `t3.micro` instances |
| Load Balancing | Application Load Balancer (ALB) across 2 Availability Zones |
| Scaling | Auto Scaling Group (`MinSize=2`, `DesiredCapacity=2`, `MaxSize=3`) |
| Health Check | HTTP `GET /healthz` (expects `200 OK`) |
| IAM Role / Profile | Reuse existing `LabRole` and `LabInstanceProfile` (do not create custom IAM roles) |
| Persistence | Amazon DynamoDB (On-Demand capacity) |
| Object Storage | Private Amazon S3 bucket (Block Public Access enabled) |
| Observability | Amazon CloudWatch Logs and basic metrics/alarms |
| Disallowed Paid Services | No NAT Gateway, no CloudFront, no RDS, no Elastic IPs left unattached |
| Target Budget | ~USD 10 total project spend (absolute maximum USD 20) |

## Deployment order

Use the main AWS Academy Learner Lab in us-east-1. Confirm current credit and the session end time before provisioning. Use temporary lab credentials via a local AWS profile. Keep credentials and environment-specific files outside Git. Record spend before and after each session. Stop before reaching the USD 20 cap.

| Stack | Template | Inputs | State |
| --- | --- | --- | --- |
| portfolio-base | base.yaml | AlertEmail | Two public subnets, ALB and EC2 security groups, S3 and DynamoDB gateway endpoints, SNS email topic |
| portfolio-data | data.yaml | Account ID from AWS | On-demand portfolio-app table, expiresAt TTL, private versioned bucket and seven-day application log group |
| portfolio-app | app.yaml | CertificateArn, AppVersion, optional RequestsPerTarget and AmiId | Public ALB, two listeners, target group, launch template, Auto Scaling, alarms and dashboard |

The templates reject other regions. Table and bucket replacement or stack deletion retains the old data. Do not delete the data stack between sessions. Retained names can prevent a subsequent stack creation. Old S3 versions expire after 30 days. The app stack imports network outputs and expects the data stack's physical names. The example JSON applies to app.yaml.

### Offline verification

Run from the repository root. Docker and Go are sufficient for local database tests. Template validation requires cfn-lint. A local release needs Node dependencies installed by make setup. Use Python 3 for verification and AWS CLI for the read-only lab commands. Only run lab commands in the agreed account and window.

```bash
cfn-lint -r us-east-1 -t infra/*.yaml
for f in scripts/*.sh; do bash -n "$f" || exit 1; done
scripts/release.sh v1-local
file bin/releases/v1-local/portfolio
python3 -B -m unittest discover -s scripts
```

### Initial lab session

Use these commands only during an authorized deployment window. Set DOMAIN and ALERT_EMAIL in the shell. Request the exact domain in ACM using DNS validation. In Cloudflare add the ACM validation CNAME with proxying off. Retain it for renewal. Wait for Issued. Check that the account number matches the selected lab before continuing.

```bash
export AWS_REGION=us-east-1 AWS_DEFAULT_REGION=us-east-1
aws sts get-caller-identity --query Account
aws cloudformation deploy --stack-name portfolio-base --template-file infra/base.yaml \
  --parameter-overrides AlertEmail="${ALERT_EMAIL:?Set alert email}"
aws cloudformation deploy --stack-name portfolio-data --template-file infra/data.yaml
scripts/up.sh "${DOMAIN:?Set the certificate domain}" hello
```

Confirm the SNS subscription email. Run `python3 -B scripts/lab.py data` after the data stack settles to check table keys, billing, TTL, bucket public blocks, versioning, default encryption and log retention. Point the application CNAME at the output ALB hostname with DNS-only routing. Check HTTP redirects to HTTPS, two healthy targets in distinct zones, and the hello page before releasing. The hello stack is temporary and contains no account routes.

### Release and rollback

Before each major deployment and assessment demonstration, create an on-demand backup of portfolio-app in the selected lab. Wait for AVAILABLE. Save the backup time and identifier privately. Do not proceed on a failed backup. Record the session start and end credit, elapsed hours and any retained backup costs.

Use a clean git checkout and a new version for each upload. The labels hello and local are reserved. Run npm ci in frontend first. The upload uses conditional writes. If it fails partway, choose another version. Each release includes the Linux amd64 binary, a standard-library Python verifier, checksums for both and the startup script. The binary returns its build label in X-Release. Startup verifies the files, runs Go under a dedicated system user, starts CloudWatch Agent and checks the local release and frontend assets. A failure prevents a successful CloudFormation signal. The ALB still checks only process readiness.

During replacement a request for a new asset can reach an old target. Missing assets return an uncached 404. The browser retries initial scripts and styles at most twice, then offers a reload if React has not loaded. This reduces the risk of a blank page. Wait for a complete rollout before assessment. The old hello page cannot serve React at all. Inspect /var/log/cloud-init-output.log and journalctl -u portfolio on boot failure. The ALB terminates TLS, so secure cookies are forced by APP_ENV=production.

```bash
version="v$(git rev-parse --short HEAD)"
scripts/release.sh "$version" --upload
scripts/up.sh "$DOMAIN" "$version"
python3 scripts/verify.py "https://$DOMAIN" "$version"
python3 -B scripts/lab.py targets 2
aws autoscaling describe-auto-scaling-groups --auto-scaling-group-names portfolio-asg \
  --query 'AutoScalingGroups[0].Instances[].[InstanceId,AvailabilityZone,HealthStatus,LifecycleState]'
```

Wait for both targets to pass ALB health checks and verify the new launch template version on both instances. The initial stack needs two successful instance signals. Each rolling batch needs its own success within 15 minutes. Both the hello page and application wait for their instance to pass the load balancer check and a local /healthz request before signaling CloudFormation. A failed signal or timeout fails the rollout. Go keeps idle connections open for 75 seconds, longer than the load balancer’s default 60 seconds.

Verify the hello deployment first. Check stack events for both signals, confirm LabRole can describe target health and check /var/log/cloud-init-output.log if bootstrap fails. The helper uses stack membership. If helper installation fails, the fallback attempts a failure signal with the instance profile. Missing permissions can force a timeout. Do not expand lab permissions to bypass a failure.

Test login, save, publish and a private-window visit. For rollback run scripts/up.sh with the previous uploaded version and repeat the same checks. Verify the expected release from both instances using Session Manager and `python3 /opt/portfolio/verify.py http://127.0.0.1:8080 "$version"` with the release name set on each host. For a rollback use the previous label. Older releases built before #37 lack this script and header. For those, check the instance version tags, local binary checksum against the previous release, /healthz and a real browser visit. Keep evidence of versions and timings.

### Session end

Save screenshots and any required logs first. During approved teardown delete only the disposable stack and wait for completion.

```bash
aws cloudformation delete-stack --region us-east-1 --stack-name portfolio-app
aws cloudformation wait stack-delete-complete --region us-east-1 --stack-name portfolio-app
```

Confirm the ALB and ASG are gone, no portfolio instances remain, and no test restore tables are accruing charges. Keep the data and base stacks until final review. On the next session recreate the app stack from the saved version and update the application CNAME. After the viva review backup retention, versions and retained resources before any permanent deletion.
