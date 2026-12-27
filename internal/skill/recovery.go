package skill

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// isInstallerTempDir reports whether name matches install staging/backup
// directories created under the skills root (MkdirTemp prefixes
// ".<base>.staging-" / ".<base>.backup-"). User-chosen names that merely
// contain those substrings (e.g. "foo.backup-prod") are not matched.
func isInstallerTempDir(name string) bool {
	_, kind, ok := parseInstallerTempName(name)
	return ok && (kind == installerTempStaging || kind == installerTempBackup)
}

type installerTempKind int

const (
	installerTempStaging installerTempKind = iota + 1
	installerTempBackup
)

// parseInstallerTempName recognizes ".<base>.staging-<suffix>" and
// ".<base>.backup-<suffix>" names produced by os.MkdirTemp. The suffix is
// the canonical decimal representation of a random uint32; other suffixes
// belong to user-chosen skill names. The final marker follows the whole base.
func parseInstallerTempName(name string) (base string, kind installerTempKind, ok bool) {
	if !strings.HasPrefix(name, ".") {
		return "", 0, false
	}
	rest := name[1:]
	const staging = ".staging-"
	const backup = ".backup-"
	stagingIdx := strings.LastIndex(rest, staging)
	backupIdx := strings.LastIndex(rest, backup)

	var marker string
	var idx int
	switch {
	case stagingIdx >= 0 && (backupIdx < 0 || stagingIdx >= backupIdx):
		marker, idx, kind = staging, stagingIdx, installerTempStaging
	case backupIdx >= 0:
		marker, idx, kind = backup, backupIdx, installerTempBackup
	default:
		return "", 0, false
	}

	base = rest[:idx]
	suffix := rest[idx+len(marker):]
	token, err := strconv.ParseUint(suffix, 10, 32)
	if base == "" || err != nil || strconv.FormatUint(token, 10) != suffix {
		return "", 0, false
	}
	if strings.ContainsAny(base, `/\`) {
		return "", 0, false
	}
	return base, kind, true
}

// RecoverOrphanedInstallerDirs restores backups left behind when a force
// reinstall was interrupted after moving the old skill aside, and removes
// leftover staging directories.
func RecoverOrphanedInstallerDirs(skillsDir string) {
	_, _ = recoverOrphanedInstallerDirs(skillsDir, false)
}

// recoverOrphanedInstallerDirs restores backups left behind when a force
// reinstall was interrupted after moving the old skill aside, and removes
// leftover staging directories.
func recoverOrphanedInstallerDirs(skillsDir string, forList bool) ([]os.DirEntry, error) {
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		// List historically retried the directory read after recovery failed.
		if forList {
			return os.ReadDir(skillsDir)
		}
		return nil, err
	}
	changed := false

	type backupCandidate struct {
		path    string
		modTime time.Time
	}
	backups := map[string]backupCandidate{}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		base, kind, ok := parseInstallerTempName(name)
		if !ok {
			continue
		}
		fullPath := filepath.Join(skillsDir, name)
		if kind == installerTempStaging {
			changed = true
			_ = os.RemoveAll(fullPath)
			continue
		}

		if err := checkSkillDocument(filepath.Join(fullPath, "SKILL.md")); err != nil {
			continue
		}
		finalPath := filepath.Join(skillsDir, base)
		if _, err := os.Lstat(finalPath); err == nil {
			continue
		} else if err != nil && !os.IsNotExist(err) {
			continue
		}

		modTime := time.Time{}
		if info, err := entry.Info(); err == nil {
			modTime = info.ModTime()
		}
		if prev, exists := backups[base]; exists && !modTime.After(prev.modTime) {
			continue
		}
		backups[base] = backupCandidate{path: fullPath, modTime: modTime}
	}

	for base, candidate := range backups {
		finalPath := filepath.Join(skillsDir, base)
		if _, err := os.Lstat(finalPath); err == nil || (err != nil && !os.IsNotExist(err)) {
			continue
		}
		changed = true
		_ = os.Rename(candidate.path, finalPath)
	}
	// A recovery attempt may change directory names. Refresh in that case;
	// ordinary listings can use the already sorted directory snapshot.
	if changed && forList {
		return os.ReadDir(skillsDir)
	}
	return entries, nil
}
