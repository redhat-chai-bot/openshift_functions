package tekton

import (
	"strings"
	"testing"

	"github.com/tektoncd/pipeline/pkg/apis/config"
	tektonv1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer"
)

// Smoke tests.
// We check that we can get a task (without a panic) and that the task is a valid tekton task.
func TestGetTasks(t *testing.T) {

	tests := []struct {
		name    string
		getTask func() string
	}{
		{
			name:    "s2i",
			getTask: getS2ITask,
		},
		{
			name:    "pack",
			getTask: getBuildpackTask,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			myScheme := runtime.NewScheme()
			if err := tektonv1.AddToScheme(myScheme); err != nil {
				t.Fatal(err)
			}
			codecs := serializer.NewCodecFactory(myScheme)
			decode := codecs.UniversalDeserializer().Decode
			obj, _, err := decode([]byte(tt.getTask()), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			task, ok := obj.(*tektonv1.Task)
			if !ok {
				t.Fatalf("unexpected type: %T", obj)
			}
			t.Logf("successfully decoded task: %s\n", task.Name)

			// Run deeper validations on the task
			flags, err := config.NewFeatureFlagsFromMap(map[string]string{
				"enable-api-fields": "alpha",
			})
			if err != nil {
				t.Fatal(err)
			}
			cfg := &config.Config{
				FeatureFlags: flags,
			}
			ctx := config.ToContext(t.Context(), cfg)
			task.SetDefaults(ctx)
			apiErr := task.Validate(ctx)
			if apiErr != nil {
				t.Fatalf("%+v\n", apiErr)
			}
		})
	}
}

func TestGetTasksClusterResolver(t *testing.T) {
	// Save and restore the original values
	origTaskResolver := TaskResolver
	origClusterResolverNamespace := ClusterResolverNamespace
	t.Cleanup(func() {
		TaskResolver = origTaskResolver
		ClusterResolverNamespace = origClusterResolverNamespace
	})

	tests := []struct {
		name    string
		getTask func() string
	}{
		{
			name:    "s2i",
			getTask: getS2ITask,
		},
		{
			name:    "pack",
			getTask: getBuildpackTask,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			TaskResolver = "cluster"
			ClusterResolverNamespace = "openshift-pipelines"
			taskYAML := tt.getTask()

			myScheme := runtime.NewScheme()
			if err := tektonv1.AddToScheme(myScheme); err != nil {
				t.Fatal(err)
			}
			codecs := serializer.NewCodecFactory(myScheme)
			decode := codecs.UniversalDeserializer().Decode
			obj, _, err := decode([]byte(taskYAML), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			task, ok := obj.(*tektonv1.Task)
			if !ok {
				t.Fatalf("unexpected type: %T", obj)
			}
			t.Logf("successfully decoded task: %s\n", task.Name)

			// Verify that the cluster resolver is used instead of bundles
			if strings.Contains(taskYAML, "resolver: bundles") {
				t.Error("expected cluster resolver but found bundle resolver in rendered YAML")
			}
			if !strings.Contains(taskYAML, "resolver: cluster") {
				t.Error("expected 'resolver: cluster' in rendered YAML")
			}
			if !strings.Contains(taskYAML, "value: openshift-pipelines") {
				t.Error("expected 'value: openshift-pipelines' namespace in rendered YAML")
			}
			if strings.Contains(taskYAML, "ghcr.io/tektoncd") {
				t.Error("expected no ghcr.io reference when using cluster resolver")
			}

			// Run deeper validations on the task
			flags, err := config.NewFeatureFlagsFromMap(map[string]string{
				"enable-api-fields": "alpha",
			})
			if err != nil {
				t.Fatal(err)
			}
			cfg := &config.Config{
				FeatureFlags: flags,
			}
			ctx := config.ToContext(t.Context(), cfg)
			task.SetDefaults(ctx)
			apiErr := task.Validate(ctx)
			if apiErr != nil {
				t.Fatalf("%+v\n", apiErr)
			}
		})
	}
}

func TestClusterResolverCustomNamespace(t *testing.T) {
	// Save and restore the original values
	origTaskResolver := TaskResolver
	origClusterResolverNamespace := ClusterResolverNamespace
	t.Cleanup(func() {
		TaskResolver = origTaskResolver
		ClusterResolverNamespace = origClusterResolverNamespace
	})

	tests := []struct {
		name    string
		getTask func() string
	}{
		{
			name:    "s2i",
			getTask: getS2ITask,
		},
		{
			name:    "pack",
			getTask: getBuildpackTask,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			TaskResolver = "cluster"
			ClusterResolverNamespace = "custom-namespace"
			taskYAML := tt.getTask()

			// Verify that the custom namespace appears in rendered YAML
			if !strings.Contains(taskYAML, "value: custom-namespace") {
				t.Error("expected 'value: custom-namespace' in rendered YAML")
			}
			if strings.Contains(taskYAML, "value: openshift-pipelines") {
				t.Error("expected custom namespace, not the default openshift-pipelines")
			}

			// Verify the YAML is still valid
			myScheme := runtime.NewScheme()
			if err := tektonv1.AddToScheme(myScheme); err != nil {
				t.Fatal(err)
			}
			codecs := serializer.NewCodecFactory(myScheme)
			decode := codecs.UniversalDeserializer().Decode
			obj, _, err := decode([]byte(taskYAML), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			task, ok := obj.(*tektonv1.Task)
			if !ok {
				t.Fatalf("unexpected type: %T", obj)
			}
			t.Logf("successfully decoded task: %s\n", task.Name)
		})
	}
}

func TestClusterResolverNamespaceDefault(t *testing.T) {
	if ClusterResolverNamespace != "openshift-pipelines" {
		t.Errorf("expected default ClusterResolverNamespace to be 'openshift-pipelines', got %q", ClusterResolverNamespace)
	}
}

func TestGetTasksBundleResolverDefault(t *testing.T) {
	// Save and restore the original value
	origTaskResolver := TaskResolver
	t.Cleanup(func() {
		TaskResolver = origTaskResolver
	})

	tests := []struct {
		name    string
		getTask func() string
	}{
		{
			name:    "s2i",
			getTask: getS2ITask,
		},
		{
			name:    "pack",
			getTask: getBuildpackTask,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			TaskResolver = "bundles"
			taskYAML := tt.getTask()

			// Verify that the bundle resolver is used (default behavior)
			if !strings.Contains(taskYAML, "resolver: bundles") {
				t.Error("expected bundle resolver in rendered YAML")
			}
			if strings.Contains(taskYAML, "resolver: cluster") {
				t.Error("expected no cluster resolver in rendered YAML when TaskResolver is bundles")
			}
			if !strings.Contains(taskYAML, "ghcr.io/tektoncd") {
				t.Error("expected ghcr.io reference when using bundle resolver")
			}
		})
	}
}
