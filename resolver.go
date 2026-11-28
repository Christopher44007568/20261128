package scene

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Resolver resolves a manifest reference in a fixed order:
// explicit override, manifest directory, then search directories in the
// order supplied by the manifest and CLI.
type Resolver struct {
	ManifestDir string
	SearchDirs  []string
	Overrides   map[string]string
}

func NewResolver(manifestPath string, searchDirs []string, overrides map[string]string) (*Resolver, error) {
	absoluteManifest, err := filepath.Abs(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("resolve manifest path: %w", err)
	}
	manifestDir := filepath.Dir(absoluteManifest)
	resolver := &Resolver{
		ManifestDir: manifestDir,
		Overrides:   make(map[string]string),
	}
	for _, dir := range searchDirs {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			continue
		}
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(manifestDir, dir)
		}
		resolver.SearchDirs = append(resolver.SearchDirs, filepath.Clean(dir))
	}
	for reference, target := range overrides {
		key := cleanReference(reference)
		if key == "" {
			return nil, errors.New("empty override reference")
		}
		if strings.TrimSpace(target) == "" {
			return nil, fmt.Errorf("override for %q has an empty target", reference)
		}
		resolver.Overrides[key] = target
	}
	return resolver, nil
}

// Resolve returns the first exact candidate that exists as a regular file.
// A reference's directory component is never discarded. An invalid explicit
// override is terminal so a miss cannot silently fall through.
func (r *Resolver) Resolve(kind, reference string) (Resolution, error) {
	ref := strings.TrimSpace(reference)
	if ref == "" {
		return Resolution{}, errors.New("empty resource reference")
	}
	cleaned := cleanReference(ref)
	result := Resolution{
		Reference:  ref,
		SourcePath: ref,
		Origin:     "missing",
	}

	if override, ok := r.lookupOverride(kind, cleaned); ok {
		result.Override = override
		result.Overridden = true
		target := override
		if !filepath.IsAbs(target) {
			target = filepath.Join(r.ManifestDir, target)
		}
		target = filepath.Clean(target)
		result.Attempts = []string{target}
		if info, err := os.Stat(target); err == nil && info.Mode().IsRegular() {
			result.Path = target
			result.Origin = "override"
			return result, nil
		}
		result.Origin = "override-missing"
		return result, fmt.Errorf("explicit override %q for %s does not resolve to a regular file", override, kind)
	}

	candidates := make([]string, 0, 1+len(r.SearchDirs))
	addCandidate := func(path string) {
		path = filepath.Clean(path)
		for _, previous := range candidates {
			if previous == path {
				return
			}
		}
		candidates = append(candidates, path)
	}
	if filepath.IsAbs(filepath.FromSlash(cleaned)) {
		addCandidate(filepath.FromSlash(cleaned))
	} else {
		addCandidate(filepath.Join(r.ManifestDir, filepath.FromSlash(cleaned)))
		for _, dir := range r.SearchDirs {
			addCandidate(filepath.Join(dir, filepath.FromSlash(cleaned)))
		}
	}
	result.Attempts = append(result.Attempts, candidates...)
	for i, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			result.Origin = "invalid"
			return result, fmt.Errorf("cannot inspect exact candidate %q: %w", candidate, err)
		}
		if !info.Mode().IsRegular() {
			result.Origin = "invalid"
			return result, fmt.Errorf("exact candidate %q is not a regular file", candidate)
		}
		result.Path = candidate
		switch {
		case i == 0 && !filepath.IsAbs(filepath.FromSlash(cleaned)):
			result.Origin = "relative"
		case i == 0:
			result.Origin = "absolute"
		default:
			result.Origin = "search"
		}
		return result, nil
	}
	return result, fmt.Errorf("%s %q was not found in %d exact candidate path(s)", kind, ref, len(candidates))
}

func (r *Resolver) lookupOverride(kind, reference string) (string, bool) {
	if value, ok := r.Overrides[kind+":"+reference]; ok {
		return value, true
	}
	value, ok := r.Overrides[filepath.ToSlash(reference)]
	return value, ok
}

func cleanReference(reference string) string {
	reference = strings.TrimSpace(reference)
	if reference == "" {
		return ""
	}
	cleaned := filepath.Clean(reference)
	return filepath.ToSlash(cleaned)
}

func failureFromResolution(kind string, resolution Resolution, reason error) ResourceFailure {
	failure := ResourceFailure{
		Kind:       kind,
		Reference:  resolution.Reference,
		SourcePath: resolution.SourcePath,
		Attempts:   append([]string(nil), resolution.Attempts...),
		Override:   resolution.Override,
	}
	if reason != nil {
		failure.Reason = reason.Error()
	}
	return failure
}
