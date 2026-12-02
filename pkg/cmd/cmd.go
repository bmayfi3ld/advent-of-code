package cmd

// uses a shared global cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/bmayfi3ld/advent-of-code/pkg/timer"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{Use: "aoc"}
var twentySix = []CommandFunc{}

func GetRootCmd() *cobra.Command {
	rootCmd.AddCommand(&cobra.Command{
		Use: "2026",
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			for _, fn := range twentySix {
				err = fn()
				if err != nil {
					return err
				}
			}
			fmt.Printf("===\ntotal time %s\n---\ntime remaining %s", timer.TotalTime, time.Second - timer.TotalTime)
			return nil
		},
	})
	return rootCmd
}

// This is the type of function you want to register.
// It takes the command-line arguments and returns an error if something goes wrong.
type CommandFunc func() error

// RegisterCommand takes a root command, a name, and a function. It creates a new command
// whose name is the `name` argument and calls the provided function when run.
func RegisterCommand(name string, fn CommandFunc) {
	if !strings.Contains(name, "test") && strings.Contains(name, "2026") {
		twentySix = append(twentySix, fn)
	}
	cmd := &cobra.Command{
		Use:   name,
		Short: fmt.Sprintf("Executes the %s function", name),
		RunE: func(cmd *cobra.Command, args []string) error {
			return fn()
		},
	}
	rootCmd.AddCommand(cmd)
}

