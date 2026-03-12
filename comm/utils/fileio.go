package utils

import (
	"fmt"
	"os"
	"path/filepath"
)

func CreateAwsCredential() int {
	awsRegion := os.Getenv("AWS_REGION")
	awsAccessId := os.Getenv("AWS_ACCESS_ID")
	awsAccessKey := os.Getenv("AWS_ACCESS_PASS")
	if len(awsRegion) == 0 || len(awsAccessId) == 0 || len(awsAccessKey) == 0 {
		return 0
	}
	awsConfigData := fmt.Sprintf("[default]\nregion = %s\noutput = json\n", awsRegion)
	awsCredentialData := fmt.Sprintf("[default]\naws_access_key_id = %s\naws_secret_access_key = %s\n", awsAccessId, awsAccessKey)

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return -1
	}
	awsDir := filepath.Join(homeDir, ".aws")
	configPath := filepath.Join(awsDir, "config")
	if err := os.MkdirAll(awsDir, 0700); err != nil {
		return -2
	}
	err = os.WriteFile(configPath, []byte(awsConfigData), 0600)
	if err != nil {
		return -3
	}

	credentialsPath := filepath.Join(awsDir, "credentials")
	if err := os.MkdirAll(awsDir, 0700); err != nil {
		return -4
	}
	err = os.WriteFile(credentialsPath, []byte(awsCredentialData), 0600)
	if err != nil {
		return -5
	}

	return 1
}
