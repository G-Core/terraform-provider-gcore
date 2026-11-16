#!/usr/bin/env python3
"""Post the summary of an acceptance-test run to Slack.

    notify-slack.py --plan plan.json --artifacts artifacts --jobs jobs.json \\
        --attempt N --run-url URL

--plan is the run's matrix from plan.py. --artifacts is the directory holding
the run's downloaded artifacts, one directory per job and attempt named
acctest-<job>-<attempt>, each with the summary.json check-results.py wrote.
--jobs is the attempt's GitHub jobs as a JSON list of {"name", "conclusion",
"created_at", "started_at"}, and --attempt the run attempt to report.

After "Re-run failed jobs" the jobs that were not re-run keep the artifact of
the attempt they ran in, so every attempt's artifacts are read.

Prints the message, then posts it to the incoming webhook in SLACK_WEBHOOK_URL.
Without the variable it only prints, with a warning.
"""

import argparse
import glob
import json
import os
import sys
import urllib.request

sys.dont_write_bytecode = True  # keep __pycache__ out of .github
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import acctest_lib as lib  # noqa: E402


def main(argv=None):
    ap = argparse.ArgumentParser()
    ap.add_argument("--plan", required=True)
    ap.add_argument("--artifacts", required=True)
    ap.add_argument("--jobs", required=True)
    ap.add_argument("--attempt", required=True, type=int)
    ap.add_argument("--run-url", required=True)
    args = ap.parse_args(argv)

    # An empty file is a plan that never produced a matrix.
    with open(args.plan, encoding="utf-8") as fh:
        plan = fh.read().strip()
    plan_jobs = json.loads(plan)["include"] if plan else []
    reports = {}
    for path in glob.glob(os.path.join(args.artifacts, "acctest-*-*", "summary.json")):
        summary = lib.load_json(path)
        attempt = int(os.path.basename(os.path.dirname(path)).rsplit("-", 1)[1])
        reports.setdefault(summary["name"], {})[attempt] = summary["outcome"]
    run_jobs = lib.load_json(args.jobs)
    outcomes = lib.attempt_outcomes(reports, run_jobs, args.attempt)

    message = lib.slack_message(plan_jobs, outcomes, run_jobs, args.run_url)
    print(message)

    webhook = os.environ.get("SLACK_WEBHOOK_URL")
    if not webhook:
        print("::warning::SLACK_WEBHOOK_URL is not set; the message above was not sent")
        return
    request = urllib.request.Request(
        webhook, data=json.dumps({"text": message}).encode(),
        headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(request, timeout=30) as response:
        response.read()


if __name__ == "__main__":
    main()
