/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
	"gitlab.com/yoni-gofman/monocle/pkg/ciinput"
	"gitlab.com/yoni-gofman/monocle/pkg/monorepo"
	"gitlab.com/yoni-gofman/monocle/pkg/rubyhash"
	"gopkg.in/yaml.v3"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "monocle",
	Short: "Monocle is a tool for managing monorepos.",
	Run: func(cmd *cobra.Command, args []string) {
		start := time.Now()
		verbose, _ := cmd.Flags().GetBool("verbose")

		var traces []ciinput.TraceEvent

		// 1. Parse the Ruby-Hash --include value into Go types.
		parseStart := time.Now()
		includes, err := rubyhash.Parse(cmd.Flag("include").Value.String())
		parseDuration := time.Since(parseStart)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		// 2. Resolve @get(...) placeholders with real project lists.
		tool := cmd.Flag("tool").Value.String()
		base := cmd.Flag("base").Value.String()
		head := cmd.Flag("head").Value.String()
		cwd := cmd.Flag("cwd").Value.String()

		var strategy monorepo.Strategy
		switch tool {
		case "turbo":
			// TODO: add turbo strategy
			fmt.Fprintln(os.Stderr, "turbo strategy not yet implemented")
			os.Exit(1)
		default:
			strategy = monorepo.NewNxStrategy()
		}
		strategy = monorepo.NewCachedStrategy(strategy)

		resolver := &ciinput.Resolver{
			Strategy: strategy,
			Opts: monorepo.Options{
				Base:    base,
				Head:    head,
				Verbose: verbose,
				Cwd:     cwd,
			},
			OnTrace: func(e ciinput.TraceEvent) {
				traces = append(traces, e)
			},
		}
		resolveStart := time.Now()
		resolved, err := resolver.Resolve(includes)
		resolveDuration := time.Since(resolveStart)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		// 3. Marshal and write the resolved structure as YAML.
		output := cmd.Flag("output").Value.String()
		marshalStart := time.Now()
		wrapper := map[string]interface{}{
			"include": resolved,
		}
		yamlBytes, err := yaml.Marshal(wrapper)
		marshalDuration := time.Since(marshalStart)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		if err := os.WriteFile(output, yamlBytes, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing output file: %v\n", err)
			os.Exit(1)
		}

		if verbose {
			fmt.Fprintf(os.Stderr, "Generated pipeline written to %s\n", output)
		}

		if verbose {
			totalDuration := time.Since(start)
			fmt.Fprintln(os.Stderr, "\n--- Latency Report ---")
			w := tabwriter.NewWriter(os.Stderr, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "Step\tDetails\tDuration")
			fmt.Fprintf(w, "Bootstrap\tCLI initialization\t%v\n", parseStart.Sub(start))
			fmt.Fprintf(w, "Parse\tRuby Hash Parsing\t%v\n", parseDuration)

			for i, t := range traces {
				fmt.Fprintf(w, "Resolve [%d]\t%s\t%v\n", i+1, t.Placeholder, t.Duration)
			}

			fmt.Fprintf(w, "Resolve (Sum)\tTotal Resolve step\t%v\n", resolveDuration)
			fmt.Fprintf(w, "Marshal\tYAML generation\t%v\n", marshalDuration)
			fmt.Fprintf(w, "Total\t\t%v\n", totalDuration)
			w.Flush()
			fmt.Fprintln(os.Stderr, "----------------------")
		}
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
	rootCmd.Flags().String("cwd", ".", "directory of the monorepo")
	rootCmd.Flags().StringP("output", "o", "generated-pipeline.yml", "file name for generated YAML")
	rootCmd.Flags().BoolP("verbose", "v", false, "enable verbose output and timing information")
}
