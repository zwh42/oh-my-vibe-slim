import unittest
from unittest.mock import patch

from scripts import vibe_versions as vibe


class VibeVersionsTest(unittest.TestCase):
    def test_minimum_and_stable(self):
        package = {"info": {"version": "3.2.10", "yanked": False}}
        release = {"tag_name": "v3.2.10", "draft": False, "prerelease": False}
        self.assertEqual(vibe.versions("3.2.10", release, package), ["3.2.10"])
        self.assertEqual(vibe.versions("3.2.9", release, package), ["3.2.9", "3.2.10"])
        for changes in ({"tag_name": "v3.2.11"}, {"draft": True}, {"prerelease": True}):
            with self.assertRaises(ValueError):
                vibe.versions("3.2.9", release | changes, package)
        with self.assertRaises(ValueError):
            vibe.versions("3.3.0", release, package)
        package["info"]["yanked"] = True
        with self.assertRaises(ValueError):
            vibe.versions("3.2.9", release, package)

    @patch("scripts.vibe_versions.subprocess.check_output")
    def test_annotated_tag_uses_commit(self, output):
        output.return_value = "object\trefs/tags/v1\ncommit\trefs/tags/v1^{}\n"
        self.assertEqual(vibe.tag_commit("v1"), "commit")

    def test_credits(self):
        projects = vibe.projects()
        self.assertGreaterEqual(len(set(projects)), 10)
        for filename, title in (
            ("README.md", "Acknowledgments"),
            ("README.zh-CN.md", "致谢"),
        ):
            section = (
                (vibe.ROOT / filename)
                .read_text()
                .split(f"## {title}\n")[1]
                .split("\n## ")[0]
            )
            for url in [vibe.VIBE, *projects]:
                self.assertIn(f"]({url}", section)

    def test_release_requires_current_source_and_each_project(self):
        commit = "a" * 40
        links = [f"[revision]({url}/tree/{commit})" for url in vibe.projects()]
        review = f"""## Documentation
https://docs.mistral.ai/vibe/code/cli/agents
## Source
Vibe stable [v3.2.8]({vibe.VIBE}/releases/tag/v3.2.8) [source]({vibe.VIBE}/tree/{commit})
## Changelog
notes
## Impact
impact
## Verification
tests
## Limitations
limits
## References
""" + "\n".join(links)
        vibe.check_review(review, "v3.2.8", commit)
        for invalid in (
            review.replace("## Verification", "## Wrong"),
            review.replace("v3.2.8", "v3.2.7"),
            review.replace(commit, "b" * 40, 1),
            review.replace(links[-1], ""),
        ):
            with self.assertRaises(ValueError):
                vibe.check_review(invalid, "v3.2.8", commit)
