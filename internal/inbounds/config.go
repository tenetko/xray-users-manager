/* Package inbounds handles Xray 05_inbounds.json config
*  and ExternalSecret manifest that stores 05_inbounds.json config
 */
package inbounds

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/goccy/go-yaml"
	"github.com/tenetko/xray-users-manager/internal/users"
)

type ExternalSecretManifest map[string]any

type InboundsConfig struct {
	Inbounds []struct {
		Listen   string `json:"listen"`
		Port     int    `json:"port"`
		Protocol string `json:"protocol"`
		Settings struct {
			Clients    []XrayClient `json:"clients"`
			Decryption string       `json:"decryption"`
		} `json:"settings"`
		StreamSettings json.RawMessage `json:"streamSettings"`
		Tag            string          `json:"tag"`
	} `json:"inbounds"`
}

type XrayClient struct {
	ID   string `json:"id"`
	Flow string `json:"flow"`
}

func GetExternalSecretManifest() (ExternalSecretManifest, error) {
	var manifest ExternalSecretManifest

	file, err := os.ReadFile(os.Getenv("INBOUNDS_FILE"))
	if err != nil {
		return ExternalSecretManifest{}, err
	}

	err = yaml.Unmarshal(file, &manifest)
	if err != nil {
		return ExternalSecretManifest{}, err
	}

	return manifest, nil
}

func (e ExternalSecretManifest) GetExternalSecretTargetTemplateData() (map[string]any, error) {
	spec, ok := e["spec"].(map[string]any)
	if !ok {
		return map[string]any{}, fmt.Errorf("invalid ExternalSecret manifest: spec not found")
	}

	target, ok := spec["target"].(map[string]any)
	if !ok {
		return map[string]any{}, fmt.Errorf("invalid ExternalSecret manifest: spec.target not found")
	}

	template, ok := target["template"].(map[string]any)
	if !ok {
		return map[string]any{}, fmt.Errorf("invalid ExternalSecret manifest: spec.target.template not found")
	}

	data, ok := template["data"].(map[string]any)
	if !ok {
		return map[string]any{}, fmt.Errorf("invalid ExternalSecret manifest: spec.target.template.data not found")
	}

	return data, nil
}

func GetInboundsConfig(data map[string]any) (*InboundsConfig, error) {
	inboundsJSON, ok := data["05_inbounds.json"].(string)
	if !ok {
		return nil, fmt.Errorf("invalid ExternalSecret manifest: spec.target.template.data.05_inbounds.json not found")
	}

	var inboundsConfig InboundsConfig
	err := json.Unmarshal([]byte(inboundsJSON), &inboundsConfig)
	if err != nil {
		return nil, err
	}

	return &inboundsConfig, nil
}

func GetNewXrayClientsList(usersConfig *users.UsersConfig) []XrayClient {
	newXrayClientsList := make([]XrayClient, 0, len(usersConfig.Users))

	for _, user := range usersConfig.Users {
		newXrayClientsList = append(newXrayClientsList, XrayClient{
			ID:   user.UUID,
			Flow: "xtls-rprx-vision",
		})
	}

	return newXrayClientsList
}

func (i *InboundsConfig) SetNewXrayClientsList(usersConfig *users.UsersConfig) {
	i.Inbounds[0].Settings.Clients = GetNewXrayClientsList(usersConfig)
}

func (e *ExternalSecretManifest) WriteManifestToFile() error {
	manifestYAML, err := yaml.MarshalWithOptions(
		e,
		yaml.IndentSequence(true),
		yaml.UseLiteralStyleIfMultiline(true),
	)
	if err != nil {
		return err
	}

	if err := os.WriteFile(os.Getenv("INBOUNDS_FILE"), manifestYAML, 0o644); err != nil {
		return err
	}

	return nil
}

func MakeNewExternalSecretManifest(usersConfig *users.UsersConfig) error {
	externalSecretManifest, err := GetExternalSecretManifest()
	if err != nil {
		return err
	}

	data, err := externalSecretManifest.GetExternalSecretTargetTemplateData()
	if err != nil {
		return err
	}

	inboundsConfig, err := GetInboundsConfig(data)
	if err != nil {
		return err
	}

	inboundsConfig.SetNewXrayClientsList(usersConfig)

	inboundsConfigJSON, err := json.MarshalIndent(inboundsConfig, "", "  ")
	if err != nil {
		return err
	}

	data["05_inbounds.json"] = string(inboundsConfigJSON)

	return externalSecretManifest.WriteManifestToFile()
}
