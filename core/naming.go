package core

import (
	"path/filepath"
	"regexp"
	"strings"
)

// photoPath returns a deterministic destination path using the
// original file name. If a different link already claimed the same path
// this run, the link ID disambiguates.
func photoPath(dir, name string, linkID string, claimed map[string]string) string {
	name = sanitizeName(name)
	path := filepath.Join(dir, name)
	if owner, ok := claimed[path]; ok && owner != linkID {
		path = filepath.Join(dir, linkID[:min(8, len(linkID))]+"_"+name)
	}
	claimed[path] = linkID
	return path
}

var reservedName = regexp.MustCompile(`^(?i)(CON|PRN|AUX|NUL|COM[1-9]|LPT[1-9])(\.|$)`)

// sanitizeName makes a decrypted file name safe on every target OS,
// replacing characters Windows forbids and dodging its reserved names.
func sanitizeName(name string) string {
	name = strings.Map(func(r rune) rune {
		if r < 0x20 || strings.ContainsRune(`/\:*?"<>|`, r) {
			return '_'
		}
		return r
	}, name)
	name = strings.TrimRight(name, ". ")
	if name == "" {
		return "unnamed"
	}
	if reservedName.MatchString(name) {
		return "_" + name
	}
	return name
}
