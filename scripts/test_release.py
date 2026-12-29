"""Exercise the publication boundary without contacting GitHub."""
import hashlib
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import release

TAG = "v1.2.3"
SHA = "a" * 40


class ReleaseTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.out = Path(tmp.name)
        for name in release.archives(TAG):
            (self.out / name).write_bytes(name.encode())
        (self.out / "SHA256SUMS").write_text(release.checksums(TAG, self.out))
        self.record = None
        self.writes = []
        self.enterContext(patch.dict(os.environ, GITHUB_SHA=SHA))
        self.enterContext(patch.object(release, "gh", self.github))

    def github(self, *args):
        if args[:2] == ("api", "--paginate"):
            return json.dumps([[self.record] if self.record else []])
        if args[0] == "api" and args[-1] == ".sha":
            return SHA.encode()
        self.assertNotIn("--clobber", args)
        self.writes.append(args)
        if args[:2] == ("release", "create"):
            self.assertIn("--draft", args)
            self.assertIn("--verify-tag", args)
            self.record = dict(tag_name=TAG, id=1, draft=True, prerelease=False,
                               body=args[-1] + "\nRelease notes", assets=[])
        elif args[:2] == ("release", "upload"):
            for path in map(Path, args[3:]):
                digest = hashlib.sha256(path.read_bytes()).hexdigest()
                self.record["assets"].append(dict(name=path.name, digest="sha256:" + digest))
        else:
            self.assertEqual(args, ("api", "--method", "PATCH", "repos/{owner}/{repo}/releases/1",
                                    "-F", "draft=false"))
            self.record["draft"] = False

    def publish(self):
        release.publish(TAG, self.out)

    def test_create_resume_and_repeat(self):
        self.publish()
        self.assertFalse(self.record["draft"])
        self.assertEqual(len(self.record["assets"]), 5)
        notes = self.record["body"]
        self.record["draft"] = True
        missing = self.record["assets"].pop(0)
        self.record["assets"].append(dict(name="other"))
        self.writes.clear()
        self.publish()
        self.assertEqual(self.writes[0][3:], (str(self.out / missing["name"]),))
        self.assertEqual(self.record["body"], notes)
        self.assertEqual(len(self.record["assets"]), 6)
        self.writes.clear()
        self.publish()
        self.assertEqual(self.writes, [])

    def test_conflicts_and_unrelated_drafts_are_read_only(self):
        self.publish()
        self.writes.clear()
        first = self.record["assets"].pop(0)
        with self.assertRaisesRegex(SystemExit, "incomplete published"):
            self.publish()
        self.record["draft"] = True
        self.record["assets"][0]["digest"] = first["digest"]
        with self.assertRaisesRegex(SystemExit, "Conflicting"):
            self.publish()
        self.record["body"] = "Manual notes"
        with self.assertRaisesRegex(SystemExit, "manually prepared"):
            self.publish()
        self.assertEqual(self.writes, [])

    def test_reject_invalid_tag_and_modified_archive(self):
        for tag in ("v1.2", "1.2.3", "v01.2.3", "v1.2.3-rc1", "v1.2.3/../../other"):
            with self.assertRaises(SystemExit):
                release.archives(tag)
        next(self.out.glob("*.tar.gz")).write_bytes(b"modified")
        with self.assertRaisesRegex(SystemExit, "SHA256SUMS"):
            self.publish()
        self.assertEqual(self.writes, [])
