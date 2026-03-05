package monorepo

type nxStrategy struct{}

func NewNxStrategy() Strategy {
	return &nxStrategy{}
}

func (s *nxStrategy) GetProjects(status ProjectStatus, opts Options) ([]string, error) {
	// TODO: Implement logic
	return []string{"app1"}, nil
}
