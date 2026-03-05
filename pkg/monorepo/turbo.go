package monorepo

type turboStrategy struct{}

func NewTurboStrategy() Strategy {
	return &turboStrategy{}
}

func (s *turboStrategy) GetProjects(status ProjectStatus, opts Options) ([]string, error) {
	// TODO: Implement logic
	return []string{"app1"}, nil
}
