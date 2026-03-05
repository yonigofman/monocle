package monorepo

import (
	"os"
)

func NewStrategy() (Strategy, error) {
	if _, err := os.Stat("nx.json"); err == nil {
		return NewNxStrategy(), nil
	}
	if _, err := os.Stat("turbo.json"); err == nil {
		return NewTurboStrategy(), nil
	}
	return nil, os.ErrNotExist
}

func NewStrategyByTool(tool string) (Strategy, error) {
	switch tool {
	case "nx":
		return NewNxStrategy(), nil
	case "turbo":
		return NewTurboStrategy(), nil
	default:
		return nil, os.ErrNotExist
	}
}
