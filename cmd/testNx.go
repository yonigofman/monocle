package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"gitlab.com/yoni-gofman/monocle/pkg/monorepo"
)

var (
	status   string
	base     string
	head     string
	typeHint string
	verbose  bool
)

// testNxCmd represents the testNx command
var testNxCmd = &cobra.Command{
	Use:   "testNx",
	Short: "Test the Nx strategy by listing projects",
	Run: func(cmd *cobra.Command, args []string) {
		s := monorepo.NewNxStrategy()
		opts := monorepo.Options{
			Base:     base,
			Head:     head,
			TypeHint: typeHint,
			Verbose:  verbose,
		}

		projects, err := s.GetProjects(monorepo.ProjectStatus(status), opts)
		if err != nil {
			log.Fatalf("Failed to get projects: %v", err)
		}

		fmt.Printf("Projects (%s):\n", status)
		for _, p := range projects {
			fmt.Printf("- %s\n", p)
		}
	},
}

func init() {
	rootCmd.AddCommand(testNxCmd)

	testNxCmd.Flags().StringVarP(&status, "status", "s", "all", "Project status (all, affected, unaffected)")
	testNxCmd.Flags().StringVarP(&base, "base", "b", "", "Base branch/commit for affected projects")
	testNxCmd.Flags().StringVarP(&head, "head", "e", "", "Head branch/commit for affected projects")
	testNxCmd.Flags().StringVarP(&typeHint, "type", "t", "", "Type of projects (app, lib)")
	testNxCmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
}
