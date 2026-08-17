package ujoin

import (
	"net/url"
	"path"
)

// JoinURL joins a base URL and a reference, preserving the base's scheme and
// authority.
//
// The base path and ref are joined as path segments (cleaned with path
// semantics). This replaces the earlier path.Join(base, ref) implementation,
// which ran path.Clean over the whole string and collapsed the "://" in the
// scheme into ":/", dropping the scheme and yielding an invalid URL.
//
// If ref is itself an absolute URL (it has a scheme), it is returned as-is.
// If base cannot be parsed as an absolute URL, the function falls back to
// path.Join so plain filesystem-path callers keep their previous behavior.
func JoinURL(base, ref string) string {
	if ru, err := url.Parse(ref); err == nil && ru.IsAbs() {
		return ru.String()
	}
	bu, err := url.Parse(base)
	if err != nil || bu.Scheme == "" {
		return path.Join(base, ref)
	}
	bu.Path = path.Join(bu.Path, ref)
	return bu.String()
}
