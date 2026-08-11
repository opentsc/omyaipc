package installer

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
)

type Service struct {
	doctorPath  string
	environment []string
}

func NewService(doctorPath string, environment ...string) *Service {
	return &Service{doctorPath: doctorPath, environment: append([]string(nil), environment...)}
}

func (service *Service) Check(ctx context.Context) (Snapshot, error) {
	command := exec.CommandContext(ctx, service.doctorPath, "--json")
	if len(service.environment) > 0 {
		command.Env = append(os.Environ(), service.environment...)
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	runErr := command.Run()

	report, decodeErr := DecodeDoctor(&stdout)
	if decodeErr != nil {
		if runErr != nil {
			return Snapshot{}, fmt.Errorf("run Doctor: %w: %s", runErr, stderr.String())
		}
		return Snapshot{}, decodeErr
	}
	return BuildSnapshot(report), nil
}
