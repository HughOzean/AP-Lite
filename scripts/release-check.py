"""Check release version, Git ref and published state before modifying a release.

Invoked only on GitHub Actions. Prints the target tag and whether a draft
needs to be published into GITHUB_OUTPUT. No private signing key is required.
"""
import json
import os
from pathlib import Path
import re
import subprocess


def command(*args):
    return subprocess.check_output(args, text=True).strip()


def main():
    version = Path("VERSION").read_text().strip()
    semver = r"(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)"
    if not re.fullmatch(semver, version):
        raise SystemExit("VERSION must be a stable X.Y.Z version.")
    tag = f"v{version}"
    ref = os.environ["GITHUB_REF"]
    if ref not in {"refs/heads/main", f"refs/tags/{tag}"}:
        raise SystemExit(f"Ref {ref} does not match VERSION ({version}) or main.")

    # A tag can legitimately point to an older commit on main.
    commit = command("git", "rev-parse", "HEAD")
    subprocess.run(["git", "merge-base", "--is-ancestor", commit, "refs/remotes/origin/main"], check=True)
    local_tag = subprocess.run(["git", "rev-parse", "--verify", "--quiet", f"refs/tags/{tag}^{{commit}}"],
                               capture_output=True, text=True)
    if local_tag.returncode == 0 and local_tag.stdout.strip() != commit:
        raise SystemExit(f"Tag {tag} belongs to a different commit. Bump VERSION for a new release.")

    repo = os.environ["GITHUB_REPOSITORY"]
    pages = json.loads(command("gh", "api", "--paginate", "--slurp", f"repos/{repo}/releases?per_page=100"))
    releases = [r for page in pages for r in page]
    target = next((r for r in releases if r["tag_name"] == tag), None)
    if target and target["draft"] and local_tag.returncode and target["target_commitish"] != commit:
        raise SystemExit(f"Draft {tag} belongs to a different target commit.")
    if target and not target["draft"] and local_tag.returncode:
        raise SystemExit(f"Published {tag} has no matching Git tag in the checkout.")
    # Releasing a maintenance tag must not roll the stable download links back.
    published = [
        tuple(map(int, r["tag_name"][1:].split("."))) for r in releases
        if not r["draft"] and not r["prerelease"] and re.fullmatch("v" + semver, r["tag_name"])
    ]
    latest = tuple(map(int, version.split("."))) >= max(published, default=(0, 0, 0))
    state = "new" if target is None else ("draft" if target["draft"] else "published")
    with Path(os.environ["GITHUB_OUTPUT"]).open("a", encoding="utf-8") as out:
        out.write(f"tag={tag}\nversion={version}\nstate={state}\nlatest={str(latest).lower()}\n")
    print(f"Release {tag}: {state}, commit {commit[:12]}")


if __name__ == "__main__":
    main()
