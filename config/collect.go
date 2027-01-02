package config

type referenceGroups map[string]map[string]struct{}

func (g referenceGroups) add(ref reference) {
	group, ok := g[ref.scheme]
	if !ok {
		group = make(map[string]struct{})
		g[ref.scheme] = group
	}

	group[ref.target] = struct{}{}
}

func (e *expander) collectReferences(node any) referenceGroups {
	groups := make(referenceGroups)

	_ = walkReferences(
		node, func(match string) error {
			ref, err := parseReference(match)
			if err != nil {
				e.errs[match] = err
			} else {
				groups.add(ref)
			}

			return nil
		},
	)

	return groups
}
