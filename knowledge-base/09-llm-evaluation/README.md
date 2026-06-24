# LLM Evaluation and Quality Measurement

## Overview
Evaluation is the feedback loop that keeps LLM features reliable. This chapter covers metrics, benchmarks, and prompt testing strategies for both offline and production evaluation.

## Core metrics
- Accuracy or correctness against known answers.
- Groundedness: responses are supported by sources or context.
- Safety and policy compliance.
- Latency and time to first token.
- Cost per request and token usage.
- Consistency across repeated runs.

## Benchmarks
- Use internal benchmarks based on real user tasks.
- Compare against external benchmarks only when they match your domain.
- Track baselines and regressions over time.

## Prompt tests
- Build a small suite of golden prompts with expected outputs.
- Use automated checks for structure, key facts, and policy compliance.
- Add regression tests after every incident or bug fix.

## Evaluation workflow
- Define a test set with representative inputs.
- Run automated scoring for repeatable metrics.
- Use human review for nuanced quality and UX judgments.
- Store results with model and prompt version metadata.

## Suggested test matrix
- Critical user flows: strict pass/fail checks.
- Informational tasks: groundedness and coverage.
- Creative tasks: tone and style adherence.
- Tool-using tasks: tool selection accuracy and error handling.
