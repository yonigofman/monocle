package monorepo

type ProjectStatus string

const (
	StatusAffected   ProjectStatus = "affected"
	StatusUnaffected ProjectStatus = "unaffected"
	StatusAll        ProjectStatus = "all"
)

type Options struct {
	Base     string
	Head     string
	TypeHint string
	Verbose  bool
	Cwd      string
}

type Strategy interface {
	GetProjects(status ProjectStatus, opts Options) ([]string, error)
}
