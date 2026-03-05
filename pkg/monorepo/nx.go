package monorepo

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

var execCommand = exec.Command

type nxStrategy struct{}

func NewNxStrategy() Strategy {
	return &nxStrategy{}
}

func (s *nxStrategy) GetProjects(status ProjectStatus, opts Options) ([]string, error) {
	if status == StatusUnaffected {
		all, err := s.GetProjects(StatusAll, opts)
		if err != nil {
			return nil, err
		}
		affected, err := s.GetProjects(StatusAffected, opts)
		if err != nil {
			return nil, err
		}
		return setDifference(all, affected), nil
	}

	args := []string{"show", "projects", "--json"}

	if opts.TypeHint != "" {
		args = append(args, fmt.Sprintf("--type=%s", opts.TypeHint))
	}

	if status == StatusAffected {
		args = append(args, "--affected")
		if opts.Base != "" {
			args = append(args, fmt.Sprintf("--base=%s", opts.Base))
		}
		if opts.Head != "" {
			args = append(args, fmt.Sprintf("--head=%s", opts.Head))
		}
	}

	out, err := execCommand("npx", append([]string{"nx"}, args...)...).Output()
	if err != nil {
		return nil, err
	}

	var results []string
	if err := json.Unmarshal(out, &results); err != nil {
		return nil, err
	}

	return results, nil
}
