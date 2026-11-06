# Using Naive Bayes Mail Lab

## Quick start

Training JSON contains `label` and `text` rows. Run `go run . examples/training.json "your sample"`. The highest log score is the prediction. Unknown tokens are ignored.

## Supported workflow

1. Multinomial naive Bayes training.
2. Laplace-smoothed text classification.
3. Inspectable log scores and vocabulary size.

## Validation and troubleshooting

Run the commands in the README. Invalid inputs produce explicit errors rather than silently changing the requested operation. Browser audio requires a user gesture; microphone apps require HTTPS or localhost and permission. For file tools, supply supported input formats and writable output directories.

## Limitations

Toy local classifier; scores are not calibrated probabilities. Examples are insufficient for production spam filtering.

Tests use synthetic fixtures. These tests do not certify hardware compatibility, real-world forecast quality, trained-model accuracy, or production suitability for every input.
