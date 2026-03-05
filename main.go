/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package main

import (
	"fmt"

	"gitlab.com/yoni-gofman/monocle/pkg/monorepo"
)

func main() {
	strategy, err := monorepo.NewStrategyByTool("nx")
	if err != nil {
		panic(err)
	}
	affected, err := strategy.GetProjects(monorepo.StatusAffected, monorepo.Options{
		Base: "main",
		Head: "HEAD",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(affected)
}
