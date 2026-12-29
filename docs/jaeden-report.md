# Jaeden · Individual report working notes

Use the confirmed student ID for the final StudentID_FinalProject_Report.pdf. Record personal contributions and first-hand observations before submission.

## Contribution evidence (5%)

Review the [portfolio transaction](https://github.com/JaedenTYY/Cloudfolio/pull/24), [editor](https://github.com/JaedenTYY/Cloudfolio/pull/26) and [release](https://github.com/JaedenTYY/Cloudfolio/pull/27) changes. Identify the code and tests personally written or reviewed, link the exact commits and separate AI assistance from direct work.

## Technical analysis (5%)

The [failure test](lab-evidence.md) separates user-visible recovery from capacity recovery. The load balancer can remove an unhealthy target while Auto Scaling is still launching its replacement. The template checks /healthz every 30 seconds and requires two failures. The interval between stopping the service and the next health check varies, so the configured interval alone cannot predict the outage.

| UTC event | Evidence needed |
| --- | --- |
| Service stopped | System Manager timestamp |
| Last failed request, if any | Status trace and total failures |
| Target unhealthy | ALB target state |
| New instance launched | Scaling activity |
| Two targets healthy again | Target IDs and zones |

Calculate time to restore two healthy targets from the first and last events. Compare it with the ten-minute target. Report failed requests separately. If no failures occurred in the sample, state the sampling interval. Include a backup comparison and a recovered image checksum.

## Reflection (10%)

Which delay dominated the measured result? How did the health threshold balance premature replacement against failed requests? What did the lab budget prevent you from testing? Describe your own decision and an alternative, then explain which observation would change that choice.
