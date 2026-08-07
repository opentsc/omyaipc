package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/opentsc/omyaipc/internal/opencode"
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr, nil))
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, manager *opencode.Manager) int {
	command, version, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, "usage: omyaipc install [--version x.y.z] | upgrade [--version x.y.z] | rollback | uninstall")
		return 2
	}
	if manager == nil {
		manager, err = opencode.New(opencode.Config{})
		if err != nil {
			fmt.Fprintln(stderr, "error:", err)
			return 1
		}
	}
	switch command {
	case "install":
		result, operationErr := manager.Install(ctx, version)
		if operationErr != nil {
			return writeOperationError(stderr, operationErr)
		}
		fmt.Fprintln(stdout, "installed", result.Version, result.Digest)
	case "upgrade":
		result, operationErr := manager.Upgrade(ctx, version)
		if operationErr != nil {
			return writeOperationError(stderr, operationErr)
		}
		fmt.Fprintln(stdout, "upgraded", result.Version, result.Digest)
	case "rollback":
		resolved, operationErr := manager.Rollback(ctx)
		if operationErr != nil {
			return writeOperationError(stderr, operationErr)
		}
		fmt.Fprintln(stdout, "rolled back to", resolved)
	case "uninstall":
		if operationErr := manager.Uninstall(ctx); operationErr != nil {
			return writeOperationError(stderr, operationErr)
		}
		fmt.Fprintln(stdout, "uninstalled")
	}
	return 0
}

func parseArgs(args []string) (string, string, error) {
	if len(args) == 0 {
		return "", "", errors.New("command is required")
	}
	command := args[0]
	switch command {
	case "install", "upgrade":
		if len(args) == 1 {
			return command, "", nil
		}
		if len(args) == 3 && args[1] == "--version" && args[2] != "" {
			return command, args[2], nil
		}
	case "rollback", "uninstall":
		if len(args) == 1 {
			return command, "", nil
		}
	}
	return "", "", errors.New("invalid command arguments")
}

func writeOperationError(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "error:", err)
	if errors.Is(err, opencode.ErrSafety) {
		return 3
	}
	return 1
}
