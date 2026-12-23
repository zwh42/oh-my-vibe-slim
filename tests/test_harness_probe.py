"""Contract failures must not produce successful harness reports."""

import io
import json
import os
import subprocess
import unittest
from contextlib import redirect_stdout
from pathlib import Path
from types import SimpleNamespace
from unittest.mock import patch

from scripts import harness_probe as probe


class HarnessProbeTests(unittest.TestCase):
    def report(self, behavior):
        output = io.StringIO()
        with patch.object(probe.sys, "argv", ["probe", "installer", "cli", "--json"]), \
                patch.object(probe, "exercise", side_effect=behavior), redirect_stdout(output):
            self.assertNotEqual(probe.main(), 0)
        return json.loads(output.getvalue())

    def test_reports_partial_failure_and_timeout(self):
        def partial(*args):
            args[-1].update(plugin="pass", pre_agent="fail")

        result = self.report(partial)
        self.assertEqual(result["result"], "partial")
        self.assertIn("pre_agent", result["issues"])
        self.assertNotIn("plugin", result["issues"])
        result = self.report(subprocess.TimeoutExpired(["sensitive-path"], 1))
        self.assertEqual(result["result"], "unverified")
        self.assertNotIn("sensitive-path", str(result))

    def test_no_current_model_request(self):
        server = SimpleNamespace(server_port=12345)
        checks = dict.fromkeys(probe.CHECKS, "unverified")

        def cli(argv, **kwargs):
            self.assertNotIn("SECRET", kwargs["env"])
            self.assertEqual(kwargs["env"]["MISTRAL_API_KEY"], "local-fixture")
            if argv[0] == "cli with spaces":
                # A model-bound message from another turn carries no current marker.
                server.calls.append('<skill_content name="omv:auto"> Route silently')
            return subprocess.CompletedProcess(argv, 0)

        with probe.tempfile.TemporaryDirectory() as tmp, \
                patch.dict(os.environ, {"SECRET": "private", "MISTRAL_API_KEY": "private"}), \
                patch.object(probe.subprocess, "run", side_effect=cli) as run:
            probe.exercise("installer", "cli with spaces", Path(tmp), server, checks)
            self.assertGreater(run.call_count, 1)
        self.assertEqual(set(checks.values()), {"unverified"})
