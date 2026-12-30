"""Read-only CSC3074 evidence checks for the team's Learner Lab. Requires AWS CLI."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile

from verify import report, require


def aws(service, action, *args):
    cmd = ["aws", "--region", "us-east-1", "--output", "json",
           service, action, *args]
    try:
        result = subprocess.run(cmd, check=True, timeout=30, capture_output=True, env={**os.environ, "AWS_PAGER": ""})
    except subprocess.SubprocessError:
        sys.exit(f"Unable to verify {service} {action}. Check the lab session and permissions.")
    return json.loads(result.stdout)


def targets(expected):
    group = aws("autoscaling", "describe-auto-scaling-groups",
                "--auto-scaling-group-names", "portfolio-asg")["AutoScalingGroups"][0]
    arn = aws("elbv2", "describe-target-groups", "--names", "portfolio-tg")["TargetGroups"][0]["TargetGroupArn"]
    targets = aws("elbv2", "describe-target-health", "--target-group-arn", arn)["TargetHealthDescriptions"]
    healthy = {t["Target"]["Id"] for t in targets if t["TargetHealth"]["State"] == "healthy"}
    ready = {i["InstanceId"]: i["AvailabilityZone"] for i in group["Instances"]
             if i["LifecycleState"] == "InService" and i["HealthStatus"] == "Healthy"}
    report(check="targets", desired=group["DesiredCapacity"], in_service=ready, healthy=sorted(healthy))
    require(arn in group["TargetGroupARNs"] and group["MinSize"] == 2 and group["MaxSize"] == 3,
            "unexpected scaling group configuration")
    require(group["DesiredCapacity"] == expected == len(healthy) and healthy == set(ready)
            and len(set(ready.values())) == 2, "waiting for expected healthy capacity across both zones")


def data(bucket):
    table = ("--table-name", "portfolio-app")
    schema = aws("dynamodb", "describe-table", *table)["Table"]
    require(schema["TableStatus"] == "ACTIVE" and schema["BillingModeSummary"]["BillingMode"] == "PAY_PER_REQUEST",
            "expected an active on-demand table")
    require({k["KeyType"]: k["AttributeName"] for k in schema["KeySchema"]} == {"HASH": "PK", "RANGE": "SK"}
            and {k["AttributeName"] for k in schema["AttributeDefinitions"] if k["AttributeType"] == "S"} >= {"PK", "SK"},
            "expected string PK and SK")
    ttl = aws("dynamodb", "describe-time-to-live", *table)["TimeToLiveDescription"]
    require(ttl["TimeToLiveStatus"] == "ENABLED" and ttl["AttributeName"] == "expiresAt", "invalid TTL")
    blocks = aws("s3api", "get-public-access-block", "--bucket", bucket)["PublicAccessBlockConfiguration"]
    require(all(blocks[k] for k in ("BlockPublicAcls", "IgnorePublicAcls", "BlockPublicPolicy", "RestrictPublicBuckets")),
            "incomplete public access block")
    require(aws("s3api", "get-bucket-versioning", "--bucket", bucket)["Status"] == "Enabled", "versioning disabled")
    encryption = aws("s3api", "get-bucket-encryption", "--bucket", bucket)["ServerSideEncryptionConfiguration"]
    require(any(r["ApplyServerSideEncryptionByDefault"]["SSEAlgorithm"] == "AES256" for r in encryption["Rules"]),
            "expected SSE-S3")
    logs = aws("logs", "describe-log-groups", "--log-group-name-prefix", "/portfolio/app")["logGroups"]
    require(any(g["logGroupName"] == "/portfolio/app" and g.get("retentionInDays") == 7 for g in logs),
            "expected application logs with seven-day retention")
    report(check="data", ok=True)


def sample(bucket, table, slug, key, version):
    # Only compare a synthetic public snapshot and a designated drill object.
    require(re.fullmatch(r"portfolio-app(?:-[a-zA-Z0-9._-]+)?", table), "unexpected table name")
    require(re.fullmatch(r"[a-z0-9]+(-[a-z0-9]+)*", slug) and 3 <= len(slug) <= 40, "invalid slug")
    require(key.startswith("drill/") and version and version != "null", "supply a versioned drill object")
    lookup = {"PK": {"S": "SLUG#" + slug}, "SK": {"S": "PUBLIC"}}
    row = aws("dynamodb", "get-item", "--table-name", table, "--consistent-read",
              "--key", json.dumps(lookup))["Item"]
    require("portfolio" in row and "revision" in row, "missing snapshot or revision")
    with tempfile.TemporaryDirectory() as directory:
        path = Path(directory) / "image"
        result = aws("s3api", "get-object", "--bucket", bucket, "--key", key, "--version-id=" + version, str(path))
        require(result.get("VersionId") == version and path.stat().st_size > 0, "incorrect or empty image")
        return {"revision": row["revision"]["N"],
                "record": hashlib.sha256(json.dumps(row, sort_keys=True).encode()).hexdigest(),
                "image": hashlib.sha256(path.read_bytes()).hexdigest()}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    modes = parser.add_subparsers(dest="mode", required=True)
    modes.add_parser("targets").add_argument("expected", type=int, choices=(2, 3))
    modes.add_parser("data")
    proof = modes.add_parser("sample")
    proof.add_argument("slug")
    proof.add_argument("key")
    proof.add_argument("version")
    proof.add_argument("--restore", nargs=2, metavar=("RESTORED_TABLE", "BASELINE_JSON"))
    args = parser.parse_args()
    if args.mode == "targets":
        return targets(args.expected)
    bucket = "portfolio-media-" + aws("sts", "get-caller-identity")["Account"]
    if args.mode == "data":
        return data(bucket)
    table = "portfolio-app"
    if args.restore:
        table, baseline = args.restore
        require(table != "portfolio-app", "use a separate restored table")
    result = sample(bucket, table, args.slug, args.key, args.version)
    if args.restore:
        latest = aws("s3api", "head-object", "--bucket", bucket, "--key", args.key)
        require(latest["VersionId"] != args.version, "expected an earlier image version")
        require(result == json.loads(Path(baseline).read_text())["sample"], "restored sample differs")
    report(check="restore" if args.restore else "baseline", sample=result)


if __name__ == "__main__":
    try:
        main()
    except (ValueError, IndexError, KeyError, OSError) as exc:
        sys.exit(f"Lab check failed: {exc}")
