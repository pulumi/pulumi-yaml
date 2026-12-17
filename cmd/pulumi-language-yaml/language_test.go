// Copyright 2024, Pulumi Corporation.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"

	"github.com/pulumi/pulumi-yaml/pkg/converter"
	"github.com/pulumi/pulumi-yaml/pkg/server"

	"github.com/pulumi/pulumi/sdk/v3/go/common/resource/plugin"
	"github.com/pulumi/pulumi/sdk/v3/go/common/util/contract"
	"github.com/pulumi/pulumi/sdk/v3/go/common/util/rpcutil"
	pulumirpc "github.com/pulumi/pulumi/sdk/v3/proto/go"
	testingrpc "github.com/pulumi/pulumi/sdk/v3/proto/go/testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func runTestingHost(t *testing.T) (string, testingrpc.LanguageTestClient) {
	// We can't just go run the pulumi-test-language package because of
	// https://github.com/golang/go/issues/39172, so we build it to a temp file then run that.
	binary := t.TempDir() + "/pulumi-test-language"
	cmd := exec.CommandContext(t.Context(), "go", "build", "-o", binary,
		"github.com/pulumi/pulumi/pkg/v3/testing/pulumi-test-language") //nolint:gosec
	output, err := cmd.CombinedOutput()
	t.Logf("build output: %s", output)
	require.NoError(t, err)

	cmd = exec.Command(binary)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	stderr, err := cmd.StderrPipe()
	require.NoError(t, err)
	stderrReader := bufio.NewReader(stderr)

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		for {
			text, err := stderrReader.ReadString('\n')
			if err != nil {
				wg.Done()
				return
			}
			t.Logf("engine: %s", text)
		}
	}()

	err = cmd.Start()
	require.NoError(t, err)

	stdoutBytes, err := io.ReadAll(stdout)
	require.NoError(t, err)

	address := string(stdoutBytes)

	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(rpcutil.OpenTracingClientInterceptor()),
		grpc.WithStreamInterceptor(rpcutil.OpenTracingStreamClientInterceptor()),
		rpcutil.GrpcChannelOptions(),
	)
	require.NoError(t, err)

	client := testingrpc.NewLanguageTestClient(conn)

	t.Cleanup(func() {
		assert.NoError(t, cmd.Process.Kill())
		wg.Wait()
		// We expect this to error because we just killed it.
		contract.IgnoreError(cmd.Wait())
	})

	return address, client
}

// Add test names here that are expected to fail and the reason why they are failing
var expectedFailures = map[string]string{
	"l1-builtin-can":                 "#721 generation unimplemented",
	"l1-builtin-object":              "Unknown Function; YAML does not support fn::entries",
	"l1-builtin-try":                 "#721 generation unimplemented",
	"l1-config-secret":               "*model.BinaryOpExpression; Unimplemented! Needed for  aNumber + 1.25",
	"l1-config-types-object":         "not yet implemented",
	"l1-config-types-primitive":      "not yet implemented",
	"l2-builtin-object":              "Unknown Function; YAML does not support fn::entries",
	"l2-component-call-simple":       "#722 generation unimplemented",
	"l2-component-property-deps":     "Traversal not allowed on function result",
	"l2-module-format":               "https://github.com/pulumi/pulumi-yaml/issues/951",
	"l2-provider-call":               "Traversal not allowed on function result",
	"l2-provider-call-explicit":      "Traversal not allowed on function result",
	"l2-resource-elide-unknowns":     `*model.BinaryOpExpression; Unimplemented! Needed for  unknown.output == "hello"`,
	"l2-resource-optional":           "*model.ConditionalExpression; Unimplemented! YAML does not support conditional expressions",
	"l2-resource-primitive-defaults": "missing required property boolean: YAML runtime does not apply primitive defaults",
	"l2-resource-config-objects":     "unrecognized type 'map(bool)' for config variable; undefined variable plainBooleanMap",
	"l2-resource-config-primitives":  "*model.BinaryOpExpression; Unimplemented! Needed for  plainNumber + 0.5",
	"l2-snake-names":                 "not handled correctly",

	"l2-resource-option-hooks":          "Failing after updating to 3.232",
	"l1-builtin-min-max":                "Failing after updating to 3.232",
	"l2-id-type":                        "Failing after updating to 3.232",
	"l2-resource-primitive-conversions": "Failing after updating to 3.232",
	"l2-name-conflicts":                 "Failing after updating to 3.232",
	"l2-index-mod":                      "Failing after updating to 3.232",

	"l2-resource-hook-ignore-errors": "Failing after updating to 3.239: *pcl.Hook generation unimplemented",
	"l2-resource-hook-after-failure": "Failing after updating to 3.239: *pcl.Hook generation unimplemented",
	"l2-resource-hook-on-error":      "*pcl.Hook generation unimplemented (added in 3.254)",
	"l2-resource-hook-panic":         "*pcl.Hook generation unimplemented (added in 3.257)",
	"l1-config-types-optional":       "Failing after updating to 3.239: YAML runtime rejects 'list<union(none, string)>' config type",

	"provider-alias-component":               "needs YAML testdata for the Simple component provider plus alias-migration support",
	"provider-ignore-changes-component":      "needs YAML testdata for the Simple component provider plus ignoreChanges support",
	"provider-replacement-trigger-component": "needs YAML testdata for the Simple component provider plus replaceOnChanges support",

	"l1-stack-reference":          "Unknown Function; YAML does not support fn::unsecret",
	"l2-resource-read":            "*pcl.ReadResource generation unimplemented",
	"l2-resource-read-depends-on": "*pcl.ReadResource generation unimplemented (added in 3.264)",
	"l2-component-call-plain":     "Unknown Function; YAML does not support fn::call",

	"l1-expand-final": "Added by v3.243.0, not yet passing",

	"l2-primitive-ref-optional":     "Added by v3.246.0: YAML does not support '== null' comparisons or conditional expressions",
	"l2-provider-config-enum":       "Added by v3.246.0: YAML does not type-check enum values read from a provider's output",
	"l2-resource-schema-secret":     "Added by v3.246.0: YAML does not mark schema-declared secret outputs as secret",
	"l2-config-default-from-invoke": "Added by v3.246.0: YAML does not support config defaults derived from an invoke result",

	"l2-invoke-multi-argument": "Added by v3.251.0: YAML does not support multi-argument invokes",

	"l1-for-expression": "Added by v3.257.0: Pulumi YAML cannot represent for loops",

	"l2-invoke-dependencies":         "Tightened by v3.256.0: YAML invokes eagerly instead of declaring invoke dependencies to the engine",
	"l2-invoke-depends-on-component": "Added by v3.256.0: YAML invokes eagerly and registers remote components as custom resources, so the engine gates on them forever",

	"l1-component-sourceless": "Added by v3.259.0: *pcl.Component generation unimplemented",

	"l2-resource-read-unknown": "Added by v3.260.0: *pcl.ReadResource generation unimplemented (panics in GenerateProject)",
	"l2-invoke-default-argument": "Added by v3.260.0: YAML runtime does not apply schema defaults for omitted invoke arguments " +
		"(invokeWithDefault fails with 'missing value')",
	"l2-map-keys-invoke-call": "Added by v3.260.0: Traversal not allowed on function result; YAML cannot traverse fn::call results",
	"l2-discriminated-union-marked-key": "Added by v3.260.0: YAML runtime turns the discriminant string into an empty object " +
		"and drops secretness when a union output is passed to a union input",
	"l2-kebab-names": "Tightened by v3.260.0 to use kebab-case property names: " +
		"YAML does not support index access into object properties (${res[\"the-output\"]})",

	"l1-builtin-range": "Added by v3.265.0: Unknown Function; YAML does not support fn::range",
	"l2-failed-create-continue-on-error-read": "Added by v3.265.0: *pcl.ReadResource generation unimplemented " +
		"(panics in GenerateProject)",

	"l2-explicit-extension-provider": "Added by v3.266.0: expected exactly 1 resources of type \"pulumi:providers:extbase\"; " +
		"YAML registers packages with ctx.RegisterPackage, so the Go SDK does not map the extension to its " +
		"base provider and the extension resource gets a default provider",

	"l2-invoke-per-value-deps": "Added by v3.268.0: unexpected d.Dependencies (extra element a); the YAML runtime " +
		"awaits every invoke argument and unions their dependencies onto the result instead of passing " +
		"output values through the invoke",

	"l2-recover-invoke":      "Added by v3.269.0: Unknown Function; YAML does not support fn::recover",
	"l2-call-per-value-deps": "Added by v3.269.0: Unknown Function; YAML does not support fn::call",
	"l2-extension-borrowed-type": "Added by v3.269.0: missing expected dependency borrowbase; " +
		"GetProgramDependencies reports only packages named by resource types, not the base package " +
		"whose types the extension schema borrows",

	"l2-resource-read-id-rewrite": "Added by v3.271.0: *pcl.ReadResource generation unimplemented " +
		"(panics in GenerateProject)",
	"l2-failed-read-continue-on-error": "Added by v3.271.0: *pcl.ReadResource generation unimplemented " +
		"(panics in GenerateProject)",
	"l2-failed-create-component-continue-on-error": "Added by v3.272.0: *model.BinaryOpExpression; " +
		`Unimplemented! Needed for  comp.value == "hello"`,

	"l1-operator-precedence": "Added by v3.273.0: *model.BinaryOpExpression; Unimplemented! Needed for ( (1 + 2)) * 3",
	"l2-resource-exists":     "Added by v3.273.0: Unknown Function; YAML does not support fn::resourceExists",

	"provider-nested-construct-failure": "Added by v3.279.0: Wrapper reports a secondary 'waiting for RPCs: " +
		"resource monitor shut down' error; the Go SDK's provider.Construct does not suppress " +
		"pulumi-error-already-reported errors (only pulumi.Run does)",

	"l2-quoted-names": "Added by v3.280.0: Cannot index into 'first' (type " +
		"quoted-names:_my-module.v2/sub_3:-Resource_v1.x/thing-2); Index property access is only " +
		"allowed on Maps and Lists",
	"l2-resource-failure-source-context": "Added by v3.280.0: the source context of a failed resource " +
		"points at pkg/pulumiyaml/run.go, not at the resource in Main.yaml",

	"l1-config-missing": "Added by v3.281.0: YAML reports \"missing required configuration variable 'plain'; " +
		"run `pulumi config` to set\", without the project namespace or the `pulumi config set` command",
}

// Add test names here that are expected to fail the converter (eject) round-trip test.
var expectedEjectFailures = map[string]string{}

func log(t *testing.T, name, message string) {
	if os.Getenv("PULUMI_LANGUAGE_TEST_SHOW_FULL_OUTPUT") != "true" {
		// Cut down logs so they don't overwhelm the test output
		if len(message) > 1024 {
			message = message[:1024] + "... (truncated, run with PULUMI_LANGUAGE_TEST_SHOW_FULL_OUTPUT=true to see full logs))"
		}
	}
	t.Logf("%s: %s", name, message)
}

func TestLanguage(t *testing.T) {
	t.Parallel()

	engineAddress, engine := runTestingHost(t)

	tests, err := engine.GetLanguageTests(t.Context(), &testingrpc.GetLanguageTestsRequest{})
	require.NoError(t, err)

	cancel := make(chan bool)
	// Run the language plugin
	handle, err := rpcutil.ServeWithOptions(rpcutil.ServeOptions{
		Init: func(srv *grpc.Server) error {
			pulumirpc.RegisterLanguageRuntimeServer(srv, server.NewLanguageHost(engineAddress, ""))
			pulumirpc.RegisterConverterServer(srv, plugin.NewConverterServer(converter.New()))
			return nil
		},
		Cancel: cancel,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		close(cancel)
		assert.NoError(t, <-handle.Done)
	})

	// Create a temp project dir for the test to run in
	rootDir := t.TempDir()

	snapshotDir := "./testdata/"

	// Prepare to run the tests
	prepare, err := engine.PrepareLanguageTests(t.Context(), &testingrpc.PrepareLanguageTestsRequest{
		LanguagePluginName:    "yaml",
		LanguagePluginTarget:  fmt.Sprintf("127.0.0.1:%d", handle.Port),
		TemporaryDirectory:    rootDir,
		SnapshotDirectory:     snapshotDir,
		ConverterPluginTarget: fmt.Sprintf("127.0.0.1:%d", handle.Port),
		ProvidersDirectory:    "testdata/providers",
	})
	require.NoError(t, err)

	//nolint:paralleltest // YAML runtime is stateful and not safe to run in parallel.
	for _, tt := range tests.Tests {
		t.Run(tt, func(t *testing.T) {
			if strings.HasPrefix(tt, "l3-") {
				t.Skip("YAML does not support level three tests")
			}
			if strings.HasPrefix(tt, "policy-") {
				t.Skip("YAML does not support policy tests")
			}
			if expected, ok := expectedFailures[tt]; ok {
				t.Skipf("Skipping known failure: %s", expected)
			}

			result, err := engine.RunLanguageTest(t.Context(), &testingrpc.RunLanguageTestRequest{
				Token:            prepare.Token,
				Test:             tt,
				SkipConvertTests: has(expectedEjectFailures, tt),
			}, grpc.MaxCallRecvMsgSize(1024*1024*1024))

			require.NoError(t, err)
			for _, msg := range result.Messages {
				t.Log(msg)
			}
			log(t, "stdout", result.Stdout)
			log(t, "stderr", result.Stderr)
			assert.True(t, result.Success)
		})
	}
}

func has[K comparable, V any, M ~map[K]V](m M, k K) bool { _, ok := m[k]; return ok }
