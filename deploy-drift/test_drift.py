import contextlib
import io
import runpy
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

check = runpy.run_path(str(Path(__file__).with_name("openpak-drift-check")))


class DriftTests(unittest.TestCase):
    def test_running_timer(self):
        state = check["auto_update_state"]
        with patch.dict(state.__globals__, sh=unittest.mock.Mock(side_effect=["enabled", "", "activating", "12:00"])):
            self.assertEqual(state(), ("enabled", "in progress since 12:00"))

    def test_local_image_still_flagged(self):
        run = check["main"]
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            (root / "example.container").write_text("[Container]\nImage=ghcr.io/openpak/example:latest\nAutoUpdate=registry\n")
            with patch.dict(run.__globals__, QDIR=root, DEPLOY=root, REPORT=root / "report", ROLE="secondary",
                            auto_update_state=lambda: ("enabled", "in progress"),
                            reg_tags=lambda name: ["1.0.0", "latest"], reg_digest=lambda *args: "new",
                            running_digests=lambda name: (True, set(), "localhost/example:pilot"), sh=lambda *args: ""):
                with contextlib.redirect_stdout(io.StringIO()):
                    self.assertEqual(run(), 1)
            report = (root / "report").read_text()
            self.assertIn("running a local build", report)
            self.assertNotIn("never", report)
