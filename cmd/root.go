/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"gitlab.com/yoni-gofman/monocle/pkg/rubyhash"
	"gopkg.in/yaml.v3"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "monocle",
	Short: "Monocle is a tool for managing monorepos.",
	Run: func(cmd *cobra.Command, args []string) {

		includes, err := rubyhash.Parse(cmd.Flag("include").Value.String())
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		//  print as yaml
		yamlBytes, err := yaml.Marshal(includes)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Println(string(yamlBytes))

	},
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().StringP("tool", "t", "", "tool to use for monorepo management")
	rootCmd.Flags().StringP("include", "i", "", "gitlab-ci include in Ruby-Hash format")
	rootCmd.Flags().String("base", "main", "base branch to compare against")
	rootCmd.Flags().String("head", "HEAD", "head branch to compare against")
}
