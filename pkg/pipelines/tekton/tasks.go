package tekton

import (
	"bytes"
	_ "embed"
	"strings"
	"text/template"

	"knative.dev/func/pkg/version"
)

var (
	FuncUtilImage = version.FuncUtilsImage
	DeployerImage string
	ScaffoldImage string
	S2IImage      string
	// TaskResolver controls how the git-clone StepAction is resolved.
	// Valid values:
	//   "bundles" (default) - upstream bundle resolver from ghcr.io
	//   "cluster" - Tekton cluster resolver (uses ClusterResolverNamespace)
	// Set via ldflags for disconnected/productized builds:
	//   -ldflags "-X knative.dev/func/pkg/pipelines/tekton.TaskResolver=cluster"
	TaskResolver = "bundles"
	// ClusterResolverNamespace is the namespace where the cluster resolver
	// looks for the git-clone StepAction. Only used when TaskResolver == "cluster".
	// Set via ldflags:
	//   -ldflags "-X knative.dev/func/pkg/pipelines/tekton.ClusterResolverNamespace=openshift-pipelines"
	ClusterResolverNamespace = "openshift-pipelines"
	//go:embed task-buildpack.yaml.tmpl
	buildpackTaskTemplate string
	//go:embed task-s2i.yaml.tmpl
	s2iTaskTemplate string
)

func init() {
	if DeployerImage == "" {
		DeployerImage = FuncUtilImage
	}
	if ScaffoldImage == "" {
		ScaffoldImage = FuncUtilImage
	}
	if S2IImage == "" {
		S2IImage = FuncUtilImage
	}
}

func getBuildpackTask() string {
	return getTask(buildpackTaskTemplate)
}

func getS2ITask() string {
	return getTask(s2iTaskTemplate)
}

// GetClusterTasks returns multi-document yaml containing tekton tasks used by func.
func GetClusterTasks() string {
	tasks := getBuildpackTask() + "\n---\n" + getS2ITask()
	tasks = strings.ReplaceAll(tasks, "kind: Task", "kind: ClusterTask")
	tasks = strings.ReplaceAll(tasks, "apiVersion: tekton.dev/v1", "apiVersion: tekton.dev/v1beta1")
	return tasks
}

func getTask(t string) string {
	tmpl, err := template.New("").Parse(t)
	if err != nil {
		panic(err)
	}
	var buff bytes.Buffer
	err = tmpl.Execute(&buff, &struct {
		DeployerImage, ScaffoldImage, S2IImage string
		UseClusterResolver                     bool
		ClusterResolverNamespace               string
	}{DeployerImage, ScaffoldImage, S2IImage, TaskResolver == "cluster", ClusterResolverNamespace})
	if err != nil {
		panic(err)
	}
	return buff.String()
}
