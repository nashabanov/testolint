package registry

import "fmt"

// Selection records the enabled state of each registered diagnostic ID.
type Selection map[ID]bool

func (s Selection) Any(ids []ID) bool {
	for _, id := range ids {
		if s[id] {
			return true
		}
	}
	return false
}

// Select applies explicit enable and disable lists to the registry defaults.
func Select(disableAll bool, enableIDs, disableIDs []string) (Selection, error) {
	enable, err := validateIDs("enable", enableIDs)
	if err != nil {
		return nil, err
	}
	disable, err := validateIDs("disable", disableIDs)
	if err != nil {
		return nil, err
	}
	// Walk the input list for stable error ordering rather than iterating a map.
	for _, id := range enableIDs {
		if disable[ID(id)] {
			return nil, fmt.Errorf("testolint: rule %s appears in both enable and disable; remove it from one list", id)
		}
	}
	selected := make(Selection, Len())
	for id, meta := range All() {
		selected[id] = !disableAll && meta.EnableByDefault
		if enable[id] {
			selected[id] = true
		}
		if disable[id] {
			selected[id] = false
		}
	}
	return selected, nil
}

func validateIDs(setting string, ids []string) (Selection, error) {
	seen := make(Selection, len(ids))
	for _, value := range ids {
		id := ID(value)
		if value == "" {
			return nil, fmt.Errorf("testolint: empty rule ID in %s; use IDs such as TESTO006", setting)
		}
		if _, ok := Lookup(id); !ok {
			return nil, fmt.Errorf("testolint: unknown rule %q in %s; use a documented TESTO### ID", value, setting)
		}
		if seen[id] {
			return nil, fmt.Errorf("testolint: duplicate rule %s in %s; list each ID once", id, setting)
		}
		seen[id] = true
	}
	return seen, nil
}
