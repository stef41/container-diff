// Package containerdiff compares two Docker images and reports differences
// in layers, environment variables, labels, exposed ports, and size.
package containerdiff

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// ImageInfo holds parsed Docker image metadata.
type ImageInfo struct {
	ID      string
	Size    int64
	Layers  []string
	Env     []string
	Labels  map[string]string
	Created string
	Arch    string
	OS      string
}

// Diff represents the differences between two images.
type Diff struct {
	Image1        string   `json:"image1"`
	Image2        string   `json:"image2"`
	SizeDiff      int64    `json:"size_diff_bytes"`
	LayerDiff     int      `json:"layer_count_diff"`
	AddedEnv      []string `json:"added_env"`
	RemovedEnv    []string `json:"removed_env"`
	AddedLabels   []string `json:"added_labels"`
	RemovedLabels []string `json:"removed_labels"`
	ArchMatch     bool     `json:"arch_match"`
}

func inspectImage(image string) (*ImageInfo, error) {
	out, err := exec.Command("docker", "inspect", image).Output()
	if err != nil {
		return nil, fmt.Errorf("failed to inspect %s: %w", image, err)
	}
	var infos []map[string]interface{}
	if err := json.Unmarshal(out, &infos); err != nil {
		return nil, fmt.Errorf("failed to parse: %w", err)
	}
	if len(infos) == 0 {
		return nil, fmt.Errorf("no data for %s", image)
	}
	raw := infos[0]
	info := &ImageInfo{Labels: make(map[string]string)}
	if id, ok := raw["Id"].(string); ok {
		info.ID = id
	}
	if size, ok := raw["Size"].(float64); ok {
		info.Size = int64(size)
	}
	if created, ok := raw["Created"].(string); ok {
		info.Created = created
	}
	if arch, ok := raw["Architecture"].(string); ok {
		info.Arch = arch
	}
	if osName, ok := raw["Os"].(string); ok {
		info.OS = osName
	}
	if config, ok := raw["Config"].(map[string]interface{}); ok {
		if env, ok := config["Env"].([]interface{}); ok {
			for _, e := range env {
				if s, ok := e.(string); ok {
					info.Env = append(info.Env, strings.SplitN(s, "=", 2)[0])
				}
			}
		}
		if labels, ok := config["Labels"].(map[string]interface{}); ok {
			for k, v := range labels {
				info.Labels[k] = fmt.Sprint(v)
			}
		}
	}
	if rootfs, ok := raw["RootFS"].(map[string]interface{}); ok {
		if layers, ok := rootfs["Layers"].([]interface{}); ok {
			for _, l := range layers {
				if s, ok := l.(string); ok {
					info.Layers = append(info.Layers, s)
				}
			}
		}
	}
	return info, nil
}

// Compare compares two Docker images and returns their differences.
func Compare(image1, image2 string) (*Diff, error) {
	info1, err := inspectImage(image1)
	if err != nil {
		return nil, err
	}
	info2, err := inspectImage(image2)
	if err != nil {
		return nil, err
	}
	diff := &Diff{
		Image1:    image1,
		Image2:    image2,
		SizeDiff:  info2.Size - info1.Size,
		LayerDiff: len(info2.Layers) - len(info1.Layers),
		ArchMatch: info1.Arch == info2.Arch,
	}
	env1 := ToSet(info1.Env)
	env2 := ToSet(info2.Env)
	diff.AddedEnv = SetDiff(env2, env1)
	diff.RemovedEnv = SetDiff(env1, env2)
	label1 := MapKeys(info1.Labels)
	label2 := MapKeys(info2.Labels)
	diff.AddedLabels = SetDiff(label2, label1)
	diff.RemovedLabels = SetDiff(label1, label2)
	return diff, nil
}

// ToSet converts a string slice to a set.
func ToSet(items []string) map[string]bool {
	s := make(map[string]bool)
	for _, i := range items {
		s[i] = true
	}
	return s
}

// MapKeys returns a set of keys from a string map.
func MapKeys(m map[string]string) map[string]bool {
	s := make(map[string]bool)
	for k := range m {
		s[k] = true
	}
	return s
}

// SetDiff returns elements in a that are not in b.
func SetDiff(a, b map[string]bool) []string {
	var result []string
	for k := range a {
		if !b[k] {
			result = append(result, k)
		}
	}
	return result
}
