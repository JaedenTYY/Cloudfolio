from unittest import TestCase
from unittest.mock import patch

import lab


class LabTests(TestCase):
    @patch("lab.report")
    @patch("lab.aws")
    def test_count_only_healthy_group_targets_in_two_zones(self, aws, _report):
        group = {"MinSize": 2, "DesiredCapacity": 2, "MaxSize": 3, "TargetGroupARNs": ["tg"],
                 "Instances": [{"LifecycleState": "InService", "HealthStatus": "Healthy",
                                "AvailabilityZone": zone, "InstanceId": zone} for zone in ("a", "b")]}
        targets = [{"Target": {"Id": zone}, "TargetHealth": {"State": "healthy"}} for zone in ("a", "b")]
        aws.side_effect = [{"AutoScalingGroups": [group]}, {"TargetGroups": [{"TargetGroupArn": "tg"}]},
                           {"TargetHealthDescriptions": targets}] * 4
        lab.targets(2)
        group["Instances"][0]["AvailabilityZone"] = "b"
        with self.assertRaises(ValueError):
            lab.targets(2)
        group["Instances"][0]["AvailabilityZone"] = "a"
        targets[0]["TargetHealth"]["State"] = "draining"
        with self.assertRaises(ValueError):
            lab.targets(2)
        targets[0]["TargetHealth"]["State"] = "healthy"
        targets[0]["Target"]["Id"] = "c"
        with self.assertRaises(ValueError):
            lab.targets(2)

    @patch("lab.aws")
    def test_read_only_sample_scope(self, aws):
        for key, version in [("uploads/private", "123"), ("drill/demo", "null")]:
            with self.assertRaises(ValueError):
                lab.sample("bucket", "portfolio-app", "test", key, version)
        aws.assert_not_called()
