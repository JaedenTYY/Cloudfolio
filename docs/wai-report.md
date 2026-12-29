# Wai · Individual report working notes

Use the confirmed student ID for the final StudentID_FinalProject_Report.pdf. Add personal contributions and first-hand observations before submission.

## Contribution evidence (5%)

Review the [account and media](https://github.com/JaedenTYY/Cloudfolio/pull/25), [browser](https://github.com/JaedenTYY/Cloudfolio/pull/26) and [networking and scaling](https://github.com/JaedenTYY/Cloudfolio/pull/27) changes. Link the exact commits and reviews that reflect your work. Distinguish your decisions and test execution from AI assistance.

## Technical analysis (5%)

The [scaling test](lab-evidence.md) compares request pressure with provisioned capacity. At an even 1,200 requests per minute, two healthy instances would each receive roughly 600. A third reduces that estimate to 400. The target is 300 per minute per target. The cap of three can therefore leave the group above target. Compare the measured request distribution and latency before drawing conclusions.

| Observation | Evidence needed |
| --- | --- |
| Load start and end | UTC timestamps and actual request rate |
| Third instance requested | Activity history and request count |
| Third target healthy | Target state and CPU |
| Return to two | Scale-in timing and capacity graph |
| User impact | p95 response time and failure percentage |

Include a redacted access-control comparison for anonymous, cross-owner and direct S3 requests. Explain why access to a public image through Go can succeed while a direct bucket read fails.

## Reflection (10%)

What did you observe about instance warmup, traffic distribution and scale-in delay? Which cost or quota affected your design? Compare the selected policy with a CPU-based alternative using your own test evidence. Record the trade-off you would revisit.
