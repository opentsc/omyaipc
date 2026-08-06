package main

import (
	"fmt"
	"os"

	"github.com/opentsc/omyaipc/internal/catalog"
	"github.com/opentsc/omyaipc/internal/config"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: schema-check <manifest|observed|plan|receipt|lock|catalog> <path>")
		os.Exit(2)
	}
	kind, path := os.Args[1], os.Args[2]
	if err := validate(kind, path); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("valid schema=%s path=%s\n", kind, path)
}

func validate(kind, path string) error {
	switch kind {
	case "manifest":
		_, err := config.LoadManifest(path)
		return err
	case "observed":
		_, err := config.LoadObserved(path)
		return err
	case "plan":
		_, err := config.LoadPlan(path)
		return err
	case "receipt":
		_, err := config.LoadInstallReceipt(path)
		return err
	case "lock":
		_, err := config.LoadInstallLock(path)
		return err
	case "catalog":
		_, err := catalog.Load(path)
		return err
	default:
		return fmt.Errorf("unknown schema kind %q", kind)
	}
}
