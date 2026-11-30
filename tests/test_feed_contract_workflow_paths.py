from pathlib import Path

workflow = Path(".github/workflows/testagram-feed-ci.yml").read_text(encoding="utf-8")
required_path = '"docs/testagram-backend-feed-contract.md"'

if workflow.count(required_path) != 2:
    raise SystemExit(
        "feed contract documentation must be included in both push and pull_request path filters"
    )

print("Feed contract documentation is covered by push and pull_request CI triggers.")
