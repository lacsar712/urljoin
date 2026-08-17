package ujoin

import "path"

// JoinURL joins base URL and ref using path.Join (breaks scheme).
func JoinURL(base, ref string) string {
	return path.Join(base, ref)
}
