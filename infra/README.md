# CloudFolio Infrastructure (`infra/`)

This directory holds Infrastructure as Code (IaC) templates and parameter examples for deploying CloudFolio on **AWS Academy Learner Lab** using **AWS CloudFormation**.

> **Important:** No AWS resources are provisioned during repository initialization. Templates will be authored and deployed in the infrastructure milestone.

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

## Planned Directory Layout

```text
infra/
├── README.md
└── cloudformation/
    ├── parameters.example.json   # Safe parameter template (copy to parameters.json locally)
    └── (future templates)        # Network, ALB/ASG compute, DynamoDB, S3, CloudWatch
```

## Cost-Control Guidelines

1. **Public Subnets + Security Groups (No NAT Gateway):** Place EC2 instances behind the ALB in public subnets (or use VPC endpoints where free) and restrict inbound application port traffic strictly to the ALB security group. This avoids ~$32/month NAT Gateway charges.
2. **Same-Origin Embedded Binary:** Serving the compiled React frontend directly from the Go binary eliminates separate frontend hosting and CloudFront complexity.
3. **Teardown Between Sessions:** Delete non-persistent compute stacks (`aws cloudformation delete-stack`) when not actively testing or demonstrating to keep total spend well under USD 10.
