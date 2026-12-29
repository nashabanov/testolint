"""Build reproducible CLI archives and resume a tag's release without replacing assets."""
import argparse
import gzip
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tarfile
import tempfile

TARGETS = ("darwin-amd64", "darwin-arm64", "linux-amd64", "linux-arm64")


def require(ok, message):
    if not ok:
        raise SystemExit(message)


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def archives(tag):
    require(re.fullmatch(r"v(?:0|[1-9][0-9]*)(?:\.(?:0|[1-9][0-9]*)){2}", tag),
            "Expected a stable vX.Y.Z tag")
    return [f"testolint-{tag[1:]}-{target}.tar.gz" for target in TARGETS]


def checksums(tag, out):
    return "".join(f"{sha(out / name)}  {name}\n" for name in archives(tag))


def build(tag, out):
    names = archives(tag)
    out.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory() as temp:
        binary = Path(temp) / "testolint"
        for target, name in zip(TARGETS, names):
            system, arch = target.split("-")
            subprocess.run(["go", "build", "-mod=readonly", "-trimpath", "-buildvcs=false",
                            "-ldflags", f"-s -w -X main.version={tag}",
                            "-o", binary, "./cmd/testolint"], check=True,
                           env=dict(os.environ, GOOS=system, GOARCH=arch, CGO_ENABLED="0"))
            # Pin archive metadata too, so a retry can compare exact bytes.
            with (out / name).open("wb") as file, gzip.GzipFile(fileobj=file, filename="", mode="wb", mtime=0) as gz, \
                    tarfile.open(fileobj=gz, mode="w") as archive:
                for path in (binary, Path("LICENSE")):
                    info = tarfile.TarInfo(path.name)
                    info.mode = 0o755 if path == binary else 0o644
                    info.size = path.stat().st_size
                    with path.open("rb") as data:
                        archive.addfile(info, data)
    (out / "SHA256SUMS").write_text(checksums(tag, out))


def gh(*args):
    return subprocess.check_output(["gh", *args])


def release(tag):
    pages = json.loads(gh("api", "--paginate", "--slurp", "repos/{owner}/{repo}/releases?per_page=100"))
    matches = [r for page in pages for r in page if r["tag_name"] == tag]
    require(len(matches) <= 1, f"Ambiguous release for {tag}")
    return matches[0] if matches else None


def publish(tag, out):
    names = [*archives(tag), "SHA256SUMS"]
    require((out / "SHA256SUMS").read_text() == checksums(tag, out), "Invalid SHA256SUMS")
    commit = os.environ["GITHUB_SHA"]
    require(gh("api", f"repos/{{owner}}/{{repo}}/commits/{tag}", "--jq", ".sha").decode().strip() == commit,
            "Tag no longer points to the tested commit")
    marker = f"<!-- testolint-release {commit} -->"
    current = release(tag)
    if current is None:
        gh("release", "create", tag, "--verify-tag", "--draft", "--generate-notes", "--notes", marker)
        current = release(tag)
    require(current and not current["prerelease"], "Missing release or prerelease")
    if current["draft"]:
        require(marker in (current["body"] or ""), "Refusing to publish a manually prepared draft")

    def missing(record):
        assets = {asset["name"]: asset for asset in record["assets"]}
        for name in names:
            if name in assets:
                asset = assets[name]
                digest = asset.get("digest")
                if not digest:
                    data = gh("api", "-H", "Accept: application/octet-stream",
                              f"repos/{{owner}}/{{repo}}/releases/assets/{asset['id']}")
                    digest = "sha256:" + hashlib.sha256(data).hexdigest()
                require(digest == "sha256:" + sha(out / name), f"Conflicting release asset: {name}")
        return [name for name in names if name not in assets]

    absent = missing(current)
    if not current["draft"]:
        require(not absent, "Refusing to alter an incomplete published release")
        return
    if absent:
        gh("release", "upload", tag, *(str(out / name) for name in absent))
    verified = release(tag)
    require(verified and verified["id"] == current["id"] and verified["draft"] and
            not verified["prerelease"] and marker in (verified["body"] or "") and not missing(verified),
            "Draft changed or upload incomplete")
    gh("api", "--method", "PATCH", f"repos/{{owner}}/{{repo}}/releases/{verified['id']}", "-F", "draft=false")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("command", choices=["build", "publish"])
    parser.add_argument("tag")
    parser.add_argument("out", type=Path)
    args = parser.parse_args()
    (build if args.command == "build" else publish)(args.tag, args.out)
