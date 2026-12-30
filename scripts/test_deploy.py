"""Exercise up.sh without the AWS CLI, a profile or a deployment."""
from pathlib import Path
import subprocess
import tempfile
import unittest


class DeploymentTests(unittest.TestCase):
    def test_reserved_build_labels(self):
        script = Path(__file__).with_name("release.sh").resolve()
        for label in ("local", "hello"):
            result = subprocess.run(["bash", str(script), label], env={"PATH": "/usr/bin:/bin"},
                                    capture_output=True, timeout=5)
            self.assertEqual(result.returncode, 2)

    def test_release_preflight(self):
        with tempfile.TemporaryDirectory() as directory:
            fake = Path(directory) / "aws"
            fake.write_text("""#!/bin/bash
set -eu
case "$1 $2" in
  "acm list-certificates") echo arn:aws:acm:us-east-1:000000000000:certificate/test ;;
  "sts get-caller-identity") echo 000000000000 ;;
  "dynamodb describe-table") echo "$STATE" ;;
  "s3 cp") printf '%s' "$MANIFEST" ;;
  "s3api head-object") [[ $* != *"/$MISSING"* ]] ;;
  "cloudformation deploy") echo SIMULATED ;;
  "cloudformation describe-stacks") echo local ;;
  *) exit 10 ;;
esac
""")
            fake.chmod(0o700)
            binary = "a" * 64 + "  portfolio"
            complete = binary + "\n" + "b" * 64 + "  verify.py"
            script = Path(__file__).with_name("up.sh").resolve()
            for state, manifest, missing, expected in [
                ("ACTIVE", complete, "none", True),
                ("ACTIVE", binary, "verify.py", True),  # pre-verifier rollback
                ("CREATING", complete, "none", False),
                ("ACTIVE", "bad checksum", "none", False),
                ("ACTIVE", complete, "portfolio", False),
                ("ACTIVE", complete, "startup.sh", False),
                ("ACTIVE", complete, "verify.py", False),
            ]:
                with self.subTest(state=state, manifest=manifest, missing=missing):
                    result = subprocess.run(["bash", str(script), "demo.example.org", "v1"],
                                            env={"PATH": directory + ":/usr/bin:/bin", "STATE": state,
                                                 "MANIFEST": manifest, "MISSING": missing},
                                            capture_output=True, timeout=5)
                    self.assertEqual(expected, result.returncode == 0, result.stderr)
                    self.assertEqual(expected, b"SIMULATED" in result.stdout)
