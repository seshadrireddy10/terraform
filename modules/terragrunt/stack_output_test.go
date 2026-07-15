package terragrunt_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gruntwork-io/terratest/modules/core/v2/files"
	"github.com/gruntwork-io/terratest/modules/core/v2/logger"
	"github.com/gruntwork-io/terratest/modules/terragrunt/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Integration test using actual terragrunt stack fixture
func TestStackOutputIntegration(t *testing.T) {
	t.Parallel()

	// Create a temporary copy of the stack fixture
	testFolder, err := files.CopyTerragruntFolderToTemp(
		"testdata/terragrunt-stack-init", "tg-stack-output-test")
	require.NoError(t, err)

	options := &terragrunt.Options{
		TerragruntDir:    testFolder + "/live",
		TerragruntBinary: "terragrunt",
		Logger:           logger.Discard,
	}

	// Initialize and apply tg using stack commands
	_, err = terragrunt.InitContextE(t,

		// stack run auto-approves by default

		// Clean up after test
		context.

			// stack run auto-approves by default
			Background(), options)
	require.NoError(t, err)

	applyOptions := &terragrunt.Options{
		TerragruntDir:    testFolder + "/live",
		TerragruntBinary: "terragrunt",
		Logger:           logger.Discard,
		TerraformArgs:    []string{"apply"},
	}
	_, err = terragrunt.StackRunContextE(t, context.Background(),

		applyOptions)
	require.NoError(t, err)

	defer func() {
		destroyOptions := &terragrunt.Options{
			TerragruntDir:    testFolder + "/live",
			TerragruntBinary: "terragrunt",
			Logger:           logger.Discard,
			TerraformArgs:    []string{"destroy"},
		}
		_, _ = terragrunt.StackRunContextE(t, context.Background(),

			destroyOptions)
	}()

	// Test string stack output - get output from mother unit
	strOutput := terragrunt.StackOutputContext(t,

		// Test getting stack output as JSON using the StackOutputJSON function
		context.Background(),

		options, "mother")
	assert.Contains(t, strOutput, "./test.txt")

	jsonOptions := &terragrunt.Options{
		TerragruntDir:    testFolder + "/live",
		TerragruntBinary: "terragrunt",
		Logger:           logger.Discard,
	}

	strOutputJSON := terragrunt.StackOutputJSONContext(t,
		// The JSON output for a single value should still be cleaned to just show the value

		// Test getting all stack outputs as JSON

		// For JSON output of all outputs, we should get valid JSON
		// But our function cleans it, so let's test it as-is
		// The JSON structure should be valid and contain our expected data

		// Parse and validate the JSON structure

		// Verify all expected stack outputs are present

		// Verify the structure of outputs

		// If not JSON format, at least verify it contains our expected values

		// Test error handling with non-existent stack output

		// Create a temporary copy of the stack fixture

		// Initialize and apply tg using stack commands

		// stack run auto-approves by default
		context.Background(), jsonOptions, "mother")

	assert.Contains(t, strOutputJSON, "./test.txt")

	allOutputsJSON := terragrunt.StackOutputJSONContext(t,

		context.Background(), jsonOptions, "")
	require.NotEmpty(t, allOutputsJSON)

	if strings.Contains(allOutputsJSON, "{") {

		var allOutputs map[string]any

		err = json.Unmarshal([]byte(allOutputsJSON), &allOutputs)
		require.NoError(t, err)

		require.Contains(t, allOutputs, "mother")
		require.Contains(t, allOutputs, "father")
		require.Contains(t, allOutputs, "chick_1")
		require.Contains(t, allOutputs, "chick_2")

		motherOutputMap := allOutputs["mother"].(map[string]any)
		assert.Equal(t, "./test.txt", motherOutputMap["output"])
	} else {

		assert.Contains(t, allOutputsJSON, "mother")
		assert.Contains(t, allOutputsJSON, "father")
		assert.Contains(t, allOutputsJSON, "chick_1")
		assert.Contains(t, allOutputsJSON, "chick_2")
	}
}

func TestStackOutputErrorHandling(t *testing.T) {
	t.Parallel()

	testFolder, err := files.CopyTerragruntFolderToTemp(
		"testdata/terragrunt-stack-init", "tg-stack-output-error-test")
	require.NoError(t, err)

	options := &terragrunt.Options{
		TerragruntDir:    testFolder + "/live",
		TerragruntBinary: "terragrunt",
		Logger:           logger.Discard,
	}

	_, err = terragrunt.InitContextE(t, context.Background(),

		options)
	require.NoError(t, err)

	applyOptions := &terragrunt.Options{
		TerragruntDir:    testFolder + "/live",
		TerragruntBinary: "terragrunt",
		Logger:           logger.Discard,
		TerraformArgs:    []string{"apply"},
	}
	_, err = terragrunt.StackRunContextE(t, context.Background(),

		applyOptions)
	require.NoError(t, err)

	// Clean up after test
	defer func() {
		destroyOptions := &terragrunt.Options{
			TerragruntDir:    testFolder + "/live",
			TerragruntBinary: "terragrunt",
			Logger:           logger.Discard,
			TerraformArgs:    []string{"destroy"}, // stack run auto-approves by default
		}
		_, _ = terragrunt.StackRunContextE(t, context.Background(),

			destroyOptions)
	}()

	// Test that non-existent stack output returns error or empty string
	output, err := terragrunt.StackOutputContextE(t, context.Background(),

		options, "non_existent_output")
	// Tg stack output might return empty string for non-existent outputs
	// rather than an error, so we need to handle both cases
	if err != nil {
		assert.Contains(t, strings.ToLower(err.Error()), "output")
	} else {
		assert.Empty(t, output, "Expected empty output for non-existent stack output")
	}
}

// Test StackOutputAll to get all stack outputs as a map
func TestStackOutputAll(t *testing.T) {
	t.Parallel()

	// Create a temporary copy of the stack fixture
	testFolder, err := files.CopyTerragruntFolderToTemp(
		"testdata/terragrunt-stack-init", "tg-stack-output-all-test")
	require.NoError(t, err)

	options := &terragrunt.Options{
		TerragruntDir:    testFolder + "/live",
		TerragruntBinary: "terragrunt",
		Logger:           logger.Discard,
	}

	// Initialize and apply tg using stack commands
	_, err = terragrunt.InitContextE(t, context.Background(),

		options)
	require.NoError(t, err)

	applyOptions := &terragrunt.Options{
		TerragruntDir:    testFolder + "/live",
		TerragruntBinary: "terragrunt",
		Logger:           logger.Discard,
		TerraformArgs:    []string{"apply"}, // stack run auto-approves by default
	}
	_, err = terragrunt.StackRunContextE(t, context.Background(),

		applyOptions)
	require.NoError(t, err)

	// Clean up after test
	defer func() {
		destroyOptions := &terragrunt.Options{
			TerragruntDir:    testFolder + "/live",
			TerragruntBinary: "terragrunt",
			Logger:           logger.Discard,
			TerraformArgs:    []string{"destroy"}, // stack run auto-approves by default
		}
		_, _ = terragrunt.StackRunContextE(t, context.Background(),

			destroyOptions)
	}()

	// Test StackOutputAll - get all outputs as a map
	allOutputs := terragrunt.StackOutputAllContext(t,

		// Verify expected outputs are present

		// Verify we can access specific output values

		// Test StackOutputListAll to get all stack output keys
		context.Background(),

		options)
	require.NotEmpty(t, allOutputs)

	require.Contains(t, allOutputs, "mother")
	require.Contains(t, allOutputs, "father")
	require.Contains(t, allOutputs, "chick_1")
	require.Contains(t, allOutputs, "chick_2")

	motherOutput := allOutputs["mother"].(map[string]any)
	assert.Equal(t, "./test.txt", motherOutput["output"])
}

func TestStackOutputListAll(t *testing.T) {
	t.Parallel()

	// Create a temporary copy of the stack fixture
	testFolder, err := files.CopyTerragruntFolderToTemp(
		"testdata/terragrunt-stack-init", "tg-stack-output-list-test")
	require.NoError(t, err)

	options := &terragrunt.Options{
		TerragruntDir:    testFolder + "/live",
		TerragruntBinary: "terragrunt",
		Logger:           logger.Discard,
	}

	// Initialize and apply using stack commands
	_, err = terragrunt.InitContextE(t, context.Background(),

		options)
	require.NoError(t, err)

	applyOptions := &terragrunt.Options{
		TerragruntDir:    testFolder + "/live",
		TerragruntBinary: "terragrunt",
		Logger:           logger.Discard,
		TerraformArgs:    []string{"apply"},
	}
	_, err = terragrunt.StackRunContextE(t, context.Background(),

		applyOptions)
	require.NoError(t, err)

	// Clean up after test
	defer func() {
		destroyOptions := &terragrunt.Options{
			TerragruntDir:    testFolder + "/live",
			TerragruntBinary: "terragrunt",
			Logger:           logger.Discard,
			TerraformArgs:    []string{"destroy"},
		}
		_, _ = terragrunt.StackRunContextE(t, context.Background(),

			destroyOptions)
	}()

	// Test StackOutputListAll - get all output keys
	keys := terragrunt.StackOutputListAllContext(t,

		// Verify expected keys are present

		// Verify we got all 4 keys

		// Test StackOutputListAllE
		context.Background(),

		options)
	require.NotEmpty(t, keys)

	require.Contains(t, keys, "mother")
	require.Contains(t, keys, "father")
	require.Contains(t, keys, "chick_1")
	require.Contains(t, keys, "chick_2")

	require.Len(t, keys, 4)
}

func TestStackOutputListAllE(t *testing.T) {
	t.Parallel()

	testFolder, err := files.CopyTerragruntFolderToTemp(
		"testdata/terragrunt-stack-init", "tg-stack-output-list-e-test")
	require.NoError(t, err)

	options := &terragrunt.Options{
		TerragruntDir:    testFolder + "/live",
		TerragruntBinary: "terragrunt",
		Logger:           logger.Discard,
	}

	_, err = terragrunt.InitContextE(t, context.Background(),

		options)
	require.NoError(t, err)

	applyOptions := &terragrunt.Options{
		TerragruntDir:    testFolder + "/live",
		TerragruntBinary: "terragrunt",
		Logger:           logger.Discard,
		TerraformArgs:    []string{"apply"},
	}
	_, err = terragrunt.StackRunContextE(t, context.Background(),

		applyOptions)
	require.NoError(t, err)

	defer func() {
		destroyOptions := &terragrunt.Options{
			TerragruntDir:    testFolder + "/live",
			TerragruntBinary: "terragrunt",
			Logger:           logger.Discard,
			TerraformArgs:    []string{"destroy"},
		}
		_, _ = terragrunt.StackRunContextE(t, context.Background(),

			destroyOptions)
	}()

	keys, err := terragrunt.StackOutputListAllContextE(t, context.Background(),

		options)
	require.NoError(t, err)
	require.NotEmpty(t, keys)
	require.Contains(t, keys, "mother")
}
