package monorepo

import (
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"testing"
)

func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	// Mock behavior based on command line arguments
	args := os.Args
	for i, arg := range args {
		if arg == "--" {
			args = args[i+1:]
			break
		}
	}

	if len(args) < 2 || args[0] != "npx" || args[1] != "nx" {
		fmt.Fprintf(os.Stderr, "invalid command: %v\n", args)
		os.Exit(1)
	}

	subCommand := args[2]
	if subCommand == "show" {
		isAffected := false
		for _, arg := range args {
			if arg == "--affected" {
				isAffected = true
				break
			}
		}

		if isAffected {
			fmt.Print(`["proj1"]`)
		} else {
			fmt.Print(`["proj1", "proj2", "proj3"]`)
		}
	}
	os.Exit(0)
}

func mockExecCommand(command string, args ...string) *exec.Cmd {
	cs := []string{"-test.run=TestHelperProcess", "--", command}
	cs = append(cs, args...)
	cmd := exec.Command(os.Args[0], cs...)
	cmd.Env = append(cmd.Env, "GO_WANT_HELPER_PROCESS=1")
	return cmd
}

func TestNxStrategy_GetProjects(t *testing.T) {
	// Override execCommand
	oldExec := execCommand
	defer func() { execCommand = oldExec }()
	execCommand = mockExecCommand

	s := NewNxStrategy()

	tests := []struct {
		name    string
		status  ProjectStatus
		opts    Options
		want    []string
		wantErr bool
	}{
		{
			name:   "All projects",
			status: StatusAll,
			opts:   Options{},
			want:   []string{"proj1", "proj2", "proj3"},
		},
		{
			name:   "Affected projects",
			status: StatusAffected,
			opts:   Options{Base: "main"},
			want:   []string{"proj1"},
		},
		{
			name:   "Unaffected projects",
			status: StatusUnaffected,
			opts:   Options{},
			want:   []string{"proj2", "proj3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.GetProjects(tt.status, tt.opts)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetProjects() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetProjects() got = %v, want %v", got, tt.want)
			}
		})
	}
}
