---
name: ml-ranking-eval-review
description: Use when a change touches features, training data, XGBoost models, ranking, or evaluation. Checks train-serve parity, leakage, seeds, and NDCG gates.
---

# ML ranking and evaluation review

A model is only as honest as its evaluation.

## Checklist

- Training and serving use the same features and the same maths.
- Features are computed from data available at prediction time.
- No future data leaks into training.
- The split is by time, not random, for search outcomes.
- Every run records: seed, model version, data snapshot, settings.
- The model version is pinned and can be rolled back.
- Offline and online metrics use the same definition.
- NDCG@10 and Precision@6 meet the recorded release gate.
- Position bias is corrected before learning from clicks.
- Labels follow the agreed rule, not a hunch.
- Class balance and missing values are reported.
- XGBoost uses `tree_method="hist"` and the CUDA path when available.
- A CPU-only path still works and is tested.
- A new model must beat the baseline on the locked holdout.
- The evaluation fixture is fixed and never used for training.

## What blocks

A change blocks on data leakage, a lower gate score without approval,
a missing seed or version, or train-serve mismatch.

## Output

Report each finding as: file, line, problem, fix. End with one line:
`PASS` or `FAIL`.
