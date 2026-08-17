package ujoin

import "net/url"

// JoinURL joins base URL and ref.
func JoinURL(base, ref string) string {
	u, err := url.Parse(base)
	if err != nil {
		return base
	}
	rel, err := url.Parse(ref)
	if err != nil {
		return base
	}
	return u.ResolveReference(rel).String()
}
