import pathlib
import unittest

ROOT = pathlib.Path(__file__).resolve().parents[1]
README = (ROOT / "README.md").read_text(encoding="utf-8")

class TestagramResearchBoundaryTests(unittest.TestCase):
    def test_main_is_the_only_live_ranking_authority(self):
        self.assertIn("Main", README)
        self.assertIn("owns live candidate retrieval", README)
        self.assertIn("final visibility checks", README)
        self.assertIn("Actions Rank", README)
        self.assertIn("offline quality evaluation only", README)

    def test_no_active_private_ranker_runtime_is_claimed(self):
        self.assertIn("not a production service", README)
        self.assertIn("do **not** describe an active Testagram production service", README)
        self.assertIn("No production system calls", README)
        self.assertIn("Do not publish the container image", README)
        self.assertNotIn("is called only by Testagram Backend", README)
        self.assertNotIn("Backend sends at most 200 authorized candidates", README)

    def test_agpl_boundary_is_explicit(self):
        self.assertIn("AGPL-3.0", README)
        self.assertIn("before any source reuse", README)

    def test_ranker_never_authorizes_or_widens_visibility(self):
        self.assertIn("Ranking output never grants access", README)
        self.assertIn("reapply authorization", README)

if __name__ == "__main__":
    unittest.main()
