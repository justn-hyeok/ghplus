import unittest
from unittest.mock import patch

import release


class ReleaseTests(unittest.TestCase):
    def test_bumps(self):
        for bump, message, expected in [
            ("auto", "perf: reduce allocations", "0.3.10"),
            ("auto", "fix: handle empty output", "0.3.10"),
            ("auto", "feat(cli): support status", "0.4.0"),
            ("auto", "feat!: remove a command", "1.0.0"),
            ("auto", "feat: update\n\nBREAKING CHANGE: changed schema", "1.0.0"),
            ("patch", "feat: opt in", "0.3.10"),
            ("minor", "fix: repair", "0.4.0"),
            ("major", "fix: repair", "1.0.0"),
        ]:
            self.assertEqual(release.next_version("0.3.9", bump, message), expected)

    @patch("release.api")
    @patch("release.git")
    def test_existing_ref_stops_before_writes(self, git, api):
        git.side_effect = ["abc", "", "main"]
        api.side_effect = [{"sha": "abc"}, {"tag_name": "v0.3.0"}, [],
                           [{"ref": "refs/tags/v0.3.1"}]]
        with self.assertRaisesRegex(SystemExit, "Already exists"):
            release.open_pr("v0.3.0", "v0.3.1", {}, "")
        self.assertTrue(all(not call.kwargs for call in api.call_args_list))
