#!/usr/bin/env python3
"""
OmniFlow Drip-Release Scheduler Engine
Mengecek branch staging harian (day-01, day-02, ... day-72),
mereplay setiap commit dari branch tersebut dengan timestamp hari rilis saat ini
agar kontribusi GitHub tercatat penuh di hari eksekusi, lalu melakukan merge
ke branch 'main' sesuai jadwal (Senin - Sabtu).
"""

import json
import os
import subprocess
import sys

TRACKING_FILE = ".github/release_tracker.json"


def run_cmd(cmd, check=False):
    result = subprocess.run(cmd, shell=True, text=True, capture_output=True)
    if check and result.returncode != 0:
        print(f"[ERROR] Command failed: {cmd}\nSTDERR: {result.stderr}")
        sys.exit(result.returncode)
    return result.returncode, result.stdout.strip(), result.stderr.strip()


def load_tracker():
    if os.path.exists(TRACKING_FILE):
        with open(TRACKING_FILE, "r", encoding="utf-8") as f:
            return json.load(f)
    return {"current_day": 1, "completed_days": [], "total_days": 72}


def save_tracker(data):
    with open(TRACKING_FILE, "w", encoding="utf-8") as f:
        json.dump(data, f, indent=2)
        f.write("\n")


def get_day_commits(day_num, target_branch):
    """Dapatkan daftar SHA commit khusus untuk branch hari ke-N secara berurutan."""
    if day_num > 1:
        prev_branch = f"origin/day-{day_num - 1:02d}"
        code, _, _ = run_cmd(f"git rev-parse --verify {prev_branch}")
        if code == 0:
            code, out, _ = run_cmd(f"git rev-list --reverse {prev_branch}..{target_branch}")
            if code == 0 and out:
                return [sha.strip() for sha in out.splitlines() if sha.strip()]

    code, base_sha, _ = run_cmd(f"git merge-base origin/main {target_branch}")
    if code == 0 and base_sha:
        code, out, _ = run_cmd(f"git rev-list --reverse {base_sha}..{target_branch}")
        if code == 0 and out:
            return [sha.strip() for sha in out.splitlines() if sha.strip()]

    return []


def main():
    tracker = load_tracker()
    day_num = tracker.get("current_day", 1)
    branch_name = f"day-{day_num:02d}"
    target_branch = f"origin/{branch_name}"

    print(f"🔍 Checking for scheduled branch: {branch_name}...")
    run_cmd("git fetch origin --prune")

    code, _, _ = run_cmd(f"git rev-parse --verify {target_branch}")
    if code != 0:
        print(f"ℹ️ Branch {branch_name} belum tersedia di remote. Menunggu giliran commit.")
        sys.exit(0)

    print(f"🚀 Found {target_branch}. Preparing drip-release to 'main'...")
    run_cmd("git checkout main", check=True)
    run_cmd("git pull origin main", check=True)

    commits = get_day_commits(day_num, target_branch)
    temp_branch = f"release/{branch_name}"
    run_cmd(f"git checkout -B {temp_branch} main", check=True)

    if commits:
        print(f"📦 Replaying {len(commits)} commit(s) from {branch_name} with today's timestamp...")
        for sha in commits:
            _, msg, _ = run_cmd(f"git log -1 --format=%B {sha}")
            cp_code, _, _ = run_cmd(f"git cherry-pick --no-commit {sha}")
            if cp_code != 0:
                # Fallback conflict resolution: ambil versi dari commit target kecuali release_tracker.json
                run_cmd("git checkout --theirs .")
                run_cmd(f"git checkout HEAD -- {TRACKING_FILE}")
                run_cmd("git add -A")
            else:
                run_cmd(f"git checkout HEAD -- {TRACKING_FILE} 2>/dev/null || true")
                run_cmd("git add -A")

            # Commit ulang dengan timestamp hari ini (--reset-author)
            msg_escaped = msg.replace('"', '\\"')
            run_cmd(f'git commit --allow-empty --reset-author -m "{msg_escaped}"', check=True)
    else:
        run_cmd(f"git merge {target_branch} --no-commit -X theirs")
        run_cmd(f"git checkout HEAD -- {TRACKING_FILE}")
        run_cmd("git add -A")
        run_cmd(
            f'git commit --allow-empty --reset-author -m "feat({branch_name}): apply daily milestone changes"',
            check=True,
        )

    # Kembali ke main dan merge dengan --no-ff
    run_cmd("git checkout main", check=True)
    run_cmd(
        f'git merge {temp_branch} --no-ff -m "feat(release): merge {branch_name} progress to main"',
        check=True,
    )
    run_cmd(f"git branch -D {temp_branch}")

    # Update tracker
    if branch_name not in tracker["completed_days"]:
        tracker["completed_days"].append(branch_name)
    tracker["current_day"] = day_num + 1
    save_tracker(tracker)

    run_cmd(f"git add {TRACKING_FILE}", check=True)
    run_cmd(
        f'git commit --reset-author -m "chore(release): mark {branch_name} as completed [skip ci]"',
        check=True,
    )
    run_cmd("git push origin main", check=True)

    print(f"✅ Successfully released {branch_name} to main!")


if __name__ == "__main__":
    main()
