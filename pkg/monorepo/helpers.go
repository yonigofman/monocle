package monorepo

func setDifference(all, exclude []string) []string {
	m := make(map[string]bool)
	for _, item := range exclude {
		m[item] = true
	}
	var diff []string
	for _, item := range all {
		if !m[item] {
			diff = append(diff, item)
		}
	}
	return diff
}
