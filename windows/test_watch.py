from contextlib import chdir
from pathlib import Path
from tempfile import TemporaryDirectory
from unittest import TestCase, main
from unittest.mock import Mock, patch

import watch


class Deployment(TestCase):
    def test_switch_and_rollback(self):
        for healthy in (True, False):
            with self.subTest(healthy=healthy), TemporaryDirectory() as tmp, chdir(tmp):
                for name, content in [("salmon.exe", "old"), ("next.exe", "new"),
                                      ("version", "old"), ("pending", "new")]:
                    Path(name).write_text(content)
                candidate = Mock()
                candidate.poll.return_value = None
                restored = Mock()
                with patch.object(watch, "serve", side_effect=[candidate, restored]), \
                     patch.object(watch, "verify_startup") as check, \
                     patch.object(watch.logging, "exception"):
                    if not healthy:
                        check.side_effect = RuntimeError("unavailable")
                    active = watch.deploy(Mock())
                check.assert_called_once_with(candidate)
                self.assertIs(active, candidate if healthy else restored)
                self.assertFalse(Path("pending").exists())
                for name in ["salmon.exe", "version"]:
                    self.assertEqual(Path(name).read_text(), "new" if healthy else "old")

    def test_skip_failed_ci(self):
        with TemporaryDirectory() as tmp, chdir(tmp), \
             patch.object(watch.urllib.request, "urlopen"), \
             patch.object(watch.json, "load", return_value={
                 "workflow_runs": [{"head_sha": "abc", "conclusion": "failure"}]}), \
             patch.object(watch, "run") as command:
            watch.update()
            command.assert_not_called()


if __name__ == "__main__":
    main()
