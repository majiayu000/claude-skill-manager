> [!IMPORTANT]
> **`sk` is retired.** The final release is [v0.3.1](https://github.com/majiayu000/claude-skill-manager/releases/tag/v0.3.1).
> It predates the install and recovery safeguards on `main`.
> **Already using `sk`?** [Locate and back up your skills](docs/migration.md)
> before changing tools. Avoid force reinstall and uninstall-first updates.
>
> - **Install a skill:** use the [Skills CLI](https://github.com/vercel-labs/skills), for example
>   `npx skills add https://github.com/anthropics/skills/tree/main/skills/docx`.
> - **Find a skill:** search the [Claude Skills Registry](https://majiayu000.github.io/claude-skill-registry/).
> - **Workflow skills from this author:** [spellbook](https://github.com/majiayu000/spellbook).
>
> Skills you already installed with `sk` stay where it put them (`~/.claude/skills/` by default).
> Registry lookups rely on the v1 compatibility files. If those files go away,
> you can still inspect your installed skills locally.

# sk - Claude Skills Manager

<p align="center">
  <a href="https://github.com/majiayu000/claude-skill-manager/releases"><img src="https://img.shields.io/github/v/release/majiayu000/claude-skill-manager?style=flat-square" alt="Release"></a>
  <img src="https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat-square&logo=go" alt="Go">
  <img src="https://img.shields.io/badge/License-MIT-blue.svg?style=flat-square" alt="License">
</p>

> **npm for Claude Code Skills** — The package manager for Claude Code skills

```
   _____ __ __
  / ___// //_/
  \__ \/ ,<
 ___/ / /| |
/____/_/ |_|
```

## Existing installations

To locate a skill, replace `docx` with the name of one you installed:

```bash
sk list
sk info docx
```

Check the reported path against the files on disk. If you set `skills_dir`
in `~/.skrc`, follow the [path and backup checks](docs/migration.md) before
moving or replacing a directory. You can keep using the files without
installing another copy of `sk`.

<details>
<summary>Legacy command reference for v0.3.1</summary>

## Demo

```
$ sk list

📦 Installed Skills

  NAME                       DESCRIPTION
───────────────────────────────────────────────────────────────────────────────
  docx                       Comprehensive document creation and editing...
  frontend-design            Create distinctive, production-grade frontend...
  superpowers                20+ battle-tested skills for Claude Code

  3 skill(s) installed
```

```
$ sk search

★ Popular Skills

Anthropic Official (anthropics/skills)
  Official Claude Code skills from Anthropic

    📦 docx                      sk install anthropics/skills/skills/docx
    📦 pdf                       sk install anthropics/skills/skills/pdf
    📦 pptx                      sk install anthropics/skills/skills/pptx
    ...
```

## Commands

| Command | Alias | Description |
|---------|-------|-------------|
| `sk install <source>` | `i`, `add` | Install a skill from GitHub |
| `sk list` | `ls`, `l` | List installed skills |
| `sk search [keyword]` | `s`, `find` | Search for skills |
| `sk info <name>` | `show` | Show skill details |
| `sk uninstall <name>` | `rm`, `remove` | Remove a skill |
| `sk update [name]` | `up`, `upgrade` | Prints guidance only. Ignore the old uninstall-first advice. |
| `sk doctor` | - | Check skills health |

## Supported Sources

```bash
# From registry by name
sk install docx

# Short format
sk install owner/repo              # Entire repo
sk install owner/repo/path         # Subdirectory (monorepo)

# Full URL
sk install https://github.com/owner/repo
sk install https://github.com/owner/repo/tree/main/path

# Examples
sk install anthropics/skills/skills/docx  # Official Anthropic skill
sk install obra/superpowers        # Community skill
```

</details>

## Finding a replacement

Search the [public registry](https://majiayu000.github.io/claude-skill-registry/)
and review the original repository, scripts and license. For new installations
see the [Skills CLI](https://github.com/vercel-labs/skills). Test the replacement
in a separate location and compare it with the copy you kept.

### Troubleshooting

- **`sk` is missing:** use the [migration guide](docs/migration.md) to locate
  installed files without reinstalling the CLI.
- **Registry search is unavailable:** run `sk doctor --registry` to inspect the
  configured registry and cache. Registry requests require network access;
  fallback featured results are not the complete catalog.
- **A skill is missing or already installed:** check the local directory and any
  custom path before trying a different installer. See the [migration guide](docs/migration.md).

Report problems with skill instructions to their original repository.

## Configuration

Skills are installed to `~/.claude/skills/` by default.

The optional config file is `~/.skrc`. To use the default directory, omit
`skills_dir`. If you set it on v0.3.1, use an absolute path. The released CLI
does not expand a leading `~/` in this setting.

```json
{
  "registry": "https://raw.githubusercontent.com/majiayu000/claude-skill-registry/main",
  "registry_ttl_hours": 24
}
```

Registry cache:
- Location: `~/.cache/sk/registry.json`
- Search index cache: `~/.cache/sk/search-index.json`
- TTL: `registry_ttl_hours` (cache is ignored after expiry)

Registry verification:

```bash
bash scripts/smoke-registry.sh
```

## Limitations

- `sk update` does not update files. [Back up your skills](docs/migration.md)
  before switching installers.
- Registry-backed search and install depend on the configured registry URL and
  network access. Featured search may show a small fallback list when the
  registry is unavailable.
- Installs are designed for public GitHub repositories and GitHub URLs. Private
  repositories, enterprise GitHub hosts, and authenticated downloads are not
  documented as supported.
- Installed skill content is copied into the configured local skills directory.
  `sk` does not sandbox, sign, or audit third-party skill content before use.

## Changelog

Release history and launch-readiness notes are tracked in [CHANGELOG.md](CHANGELOG.md).
The release checklist is documented in [docs/release.md](docs/release.md).
Registry consumer readiness is tracked in [docs/registry-consumer-spec.md](docs/registry-consumer-spec.md).

## Built With

- [Cobra](https://github.com/spf13/cobra) — CLI framework
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — Style definitions
- [Huh](https://github.com/charmbracelet/huh) — Form components

## Contributing

Maintenance has ended. No further releases are planned.

## License

MIT License - see [LICENSE](LICENSE) for details.

---

<p align="center">
  Thanks to everyone who builds and shares skills.
</p>
