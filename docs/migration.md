# Keeping skills after sk retirement

You can stop using `sk` and keep your installed skills. Their files live in
your skills directory. No registry connection or new installer is needed to
keep those files.

## Find the files before changing anything

1. Start in the directory where you used to run `sk`. If you still have the
   executable, use `sk list` and `sk info <name>` to check the reported path.
   Inspect that directory on disk too. A missing list entry does not establish
   that a skill has been deleted.
2. Without a custom setting the usual directory is `~/.claude/skills`. Check
   `skills_dir` in `~/.skrc` for an override. The v0.3.1 binary treats a
   configured value such as `~/custom-skills` literally. Also look for a
   directory named `~` under each old working directory, for example
   `ls -la './~/custom-skills'`. The quotes matter. Back up each distinct
   directory you find.
3. On macOS and Linux, `command -v sk` shows which executable your shell uses.
   Older Go installations can use the original module name
   `caude-skill-manager`. The renamed module is `claude-skill-manager`.
   A downloaded executable may simply be called `sk`. If its origin is
   unclear, use the files on disk to take inventory.

## Make a private copy and check it

Close any tools that are editing the skills. Use an absolute path to the
actual directory. If it is a symlink, use its target. Choose a backup location
outside the skills directory. This example uses a fresh folder in your home
directory on macOS or Linux.

```sh
skills="$HOME/.claude/skills"  # Adjust this to the directory you found.
(
  set -eu
  backup=$(mktemp -d "$HOME/sk-backup.XXXXXXXX")
  printf 'Backup folder: %s\n' "$backup"
  cp -Rp "$skills" "$backup/skills"
  if [ -f "$HOME/.skrc" ]; then cp -p "$HOME/.skrc" "$backup/"; fi
  diff -qr "$skills" "$backup/skills"
)
```

Check that the command succeeded and that the comparison reports no
differences. Check the copy for your edited `SKILL.md` files, scripts, assets
and hidden files. Back up any linked targets separately. **Keep the originals
until you have verified the copy.**

## Move one skill at a time

- If your current setup works, leave the directories in place. Remove calls
  to `sk update` from your own workflow. It never implemented updates.
- For a replacement, review the original source and license. Install it into
  an isolated test project with a maintained tool such as the
  [Skills CLI](https://github.com/vercel-labs/skills). Check its destination
  before proceeding. Stop if it would overwrite your existing directory.
- Compare the new files with the backup. Carry over your edits, verify which
  directory Claude Code reads, and try the skill in a fresh session. If
  something is missing, recover the copy into a separate empty directory
  and compare before switching back. Keep your backup.

## What the final release contains

[GitHub v0.3.1](https://github.com/majiayu000/claude-skill-manager/releases/tag/v0.3.1)
is the final published release. The new module's
[Go proxy entry](https://proxy.golang.org/github.com/majiayu000/claude-skill-manager/@latest)
points to the same tag. Both predate the following changes on `main`.

| Later changes | What to do on v0.3.1 |
| --- | --- |
| [Install destination checks](https://github.com/majiayu000/claude-skill-manager/commit/40b141de48ba29f0b763ed964a7dad18ab4a1878) and [alias handling](https://github.com/majiayu000/claude-skill-manager/commit/d3328eaad9b3d5e2780df7b5576aaf37f885f62c) | Confirm the physical directory even if an installed skill has the same display name. |
| [Staged replacement and recovery](https://github.com/majiayu000/claude-skill-manager/commit/631b910393d798a847acde0582e58b66a89e8f4f) | Avoid force reinstall and uninstall-first updates. A failed download can leave you without the original copy. |
| [Home-directory expansion](https://github.com/majiayu000/claude-skill-manager/commit/cb9e73d0330cc85cb2d82c75f0b1d7a03ba44ebe) | Check relative paths in previous working directories as described above. |
| [Install](https://github.com/majiayu000/claude-skill-manager/commit/1b0879d5a4e9aee08eb1eee9cf4b215aa5161d10) and [management](https://github.com/majiayu000/claude-skill-manager/commit/397bb15e6729c890e5bcbf34639c661ac4b0c9c7) checks for skill documents | Check that each `SKILL.md` is a regular file before reusing a copy. |

The published binaries still contain the original update message. Ignore its
suggestion to uninstall first. Changes to the source tree do not update an
already installed executable.
