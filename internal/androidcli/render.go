package androidcli

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"lightlaunchpad/internal/runner"
)

type RenderResult struct {
	FQN       string
	ImagePath string
}

type renderOutput struct {
	Success     bool   `json:"success"`
	Error       string `json:"error"`
	GlobalError string `json:"globalError"`
	Results     []struct {
		MethodFqn string `json:"methodFqn"`
		ImagePath string `json:"imagePath"`
	} `json:"results"`
}

func RenderSpec(path, dir, module, variant, fqn, outputDir string, env []string) runner.Spec {
	return runner.Spec{
		Name: "Render preview",
		Path: path,
		Args: []string{
			"--no-metrics",
			"preview", "render",
			"-f", "json",
			"--fqn=" + fqn,
			"--output=" + outputDir,
			TargetRef(module, variant),
		},
		Dir: dir,
		Env: env,
	}
}

func ParseRenderOutput(output []byte) ([]RenderResult, error) {
	raw := extractJSONObject(output)
	if len(raw) == 0 {
		return nil, errors.New("Unexpected Android CLI output")
	}
	var parsed renderOutput
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("Unexpected Android CLI output: %w", err)
	}
	if !parsed.Success {
		reason := parsed.GlobalError
		if reason == "" {
			reason = parsed.Error
		}
		if reason == "" {
			reason = "Rendering failed"
		}
		return nil, errors.New(reason)
	}
	var results []RenderResult
	for _, item := range parsed.Results {
		path := strings.TrimSpace(item.ImagePath)
		if path == "" {
			continue
		}
		results = append(results, RenderResult{
			FQN:       strings.TrimSpace(item.MethodFqn),
			ImagePath: path,
		})
	}
	if len(results) == 0 {
		return nil, errors.New("No preview image was generated")
	}
	return results, nil
}
