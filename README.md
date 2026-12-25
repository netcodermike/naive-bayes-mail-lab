# Naive Bayes Mail Lab

Train and evaluate a Laplace-smoothed text classifier with readable per-token evidence.

**Language:** Go · **License:** MIT · **Data:** Local by default

## What it does

- Multinomial naive Bayes training
- Laplace-smoothed text classification
- Inspectable log scores and vocabulary size

## Requirements

Go 1.23 or newer.

## Install, validate, and run

```sh
go test ./...
go run . examples/training.json "team meeting project schedule"
```

Run `--help` where supported, or follow the examples in [docs/usage.md](docs/usage.md). Input files are never overwritten unless explicitly documented.

## Usage and examples

See [docs/usage.md](docs/usage.md) for a walkthrough and [docs/architecture.md](docs/architecture.md) for implementation details. Tests are deterministic and do not require an exchange, paid API, external model, microphone, or private data.

## Boundaries

Toy local classifier; scores are not calibrated probabilities. Examples are insufficient for production spam filtering.

## Privacy

No analytics or accounts are built in. Local file tools process only the paths you supply. For model-server and weather apps, the interface and usage guide identify the destination and the data sent. Do not commit personal input files, model credentials, or generated recordings.

## Development

Run the validation commands above before submitting changes. GitHub Actions runs these checks on pushes and pull requests. See the workflow for the reproducible toolchain. A successful workflow verifies the tested paths; manual audio-device behavior is documented separately.

## Predicted label

Read prediction for the highest log score. Exact ties use the alphabetically first label. Scores remain uncalibrated.
