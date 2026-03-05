package monorepo

import (
	"encoding/json"
	"fmt"
	"log"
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

	cmd := execCommand("npx", append([]string{"nx"}, args...)...)
	if opts.Cwd != "" {
		cmd.Dir = opts.Cwd
	}
	if opts.Verbose {
		log.Printf("Running command: %s (in %s)", cmd.String(), opts.Cwd)
	}

	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("command failed: %w\nOutput: %s", err, string(out))
	}

	var results []string
	if err := json.Unmarshal(out, &results); err != nil {
		if opts.Verbose {
			log.Printf("Failed to unmarshal JSON: %v. Raw output: %s", err, string(out))
		}
		return nil, fmt.Errorf("failed to parse json: %w", err)
	}

	return results, nil
}
