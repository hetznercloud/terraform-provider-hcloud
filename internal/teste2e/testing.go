package teste2e

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/joho/godotenv"

	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/terraform-provider-hcloud/internal/testsupport"
)

var (
	// TestImage is the system image that is used in all tests
	TestImage = getEnv("TEST_IMAGE", "ubuntu-24.04")

	// TestImageID is the system image ID that is used in all tests
	TestImageID = getEnv("TEST_IMAGE_ID", "161547269")

	// TestServerType is the default server type used in all tests
	TestServerType = getEnv("TEST_SERVER_TYPE", "cpx02")

	// TestServerTypeUpgrade is the upgrade server type used in all tests
	TestServerTypeUpgrade = getEnv("TEST_SERVER_TYPE_UPGRADE", "cpx12")

	// TestArchitecture is the default architecture used in all tests, should match the architecture of the TestServerType.
	TestArchitecture = getEnv("TEST_ARCHITECTURE", string(hcloud.ArchitectureX86))

	// TestLoadBalancerType is the default Load Balancer type used in all tests
	TestLoadBalancerType = "lb11"

	// TestStorageBoxType is the default Storage Box type used in all tests
	TestStorageBoxType = getEnv("TEST_STORAGE_BOX_TYPE", "bx11")

	// TestStorageBoxTypeUpgrade is the upgrade Storage Box type used in all tests
	TestStorageBoxTypeUpgrade = getEnv("TEST_STORAGE_BOX_TYPE_UPGRADE", "bx21")

	// TestLocationName is the default location where we execute our tests.
	TestLocationName = getEnv("TEST_LOCATION", "hel1")

	// TestCertificateDomain is the domain used to create managed certificates during
	// tests. Tests using this value should skip if empty.
	//
	// The domain specified here must be available in the account running the tests.
	TestCertificateDomain = getEnv("TEST_CERTIFICATE_DOMAIN", "")

	// TestInferenceModelName is the name of the inference model that is used in all tests
	TestInferenceModelName = getEnv("TEST_INFERENCE_MODEL_NAME", "zai-org/GLM-5.3-Flash")

	// TestInferenceModelID is the id of the inference model that is used in all tests
	TestInferenceModelID = getEnv("TEST_INFERENCE_MODEL_ID", "2")

	// TestInferenceTokenTypeName is the name of the inference token type that is used in all tests
	TestInferenceTokenTypeName = getEnv("TEST_INFERENCE_TOKEN_TYPE_NAME", "usgb")

	// TestInferenceTokenTypeID is the id of the inference token type that is used in all tests
	TestInferenceTokenTypeID = getEnv("TEST_INFERENCE_TOKEN_TYPE_ID", "1")
)

// PreCheck checks if all conditions for an acceptance test are
// met.
func PreCheck(t *testing.T) func() {
	// We load the environment variables file before the test case starts (for example
	// to load the TF_ACC=1 variable need by the acceptance tests)
	if err := loadEnvFile(filepath.Join(testsupport.ProjectRoot(t), ".env")); err != nil {
		t.Fatalf("Could not load .env file: %v", err)
	}

	return func() {
		if v := os.Getenv("HCLOUD_TOKEN"); v == "" {
			t.Fatal("HCLOUD_TOKEN must be set for acceptance tests")
		}
	}
}

func loadEnvFile(filename string) error {
	if _, err := os.Stat(filename); errors.Is(err, os.ErrNotExist) {
		return nil
	}

	return godotenv.Load(filename)
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
