// Copyright 2026 The Kubeflow Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package template

import (
	"testing"

	"github.com/kubeflow/pipelines/backend/src/apiserver/model"
	"github.com/kubeflow/pipelines/backend/src/common/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A workflow manifest as stored for a previous run (for example the workflow
// embedded in a scheduled run): it already carries that run's pipeline/runid.
const previousRunWorkflow = `apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: hello-world-
  labels:
    pipeline/runid: previous-run
spec:
  entrypoint: hello
  podMetadata:
    labels:
      pipeline/runid: previous-run
  templates:
  - name: hello
    metadata:
      labels:
        app: hello
    container:
      image: docker/whalesay
`

// Regression test: Argo >= 3.7 validation copies spec.podMetadata labels onto
// every template. Template labels take precedence when Argo creates pods, so a
// validation that mutated the parsed workflow would leave the previous run's
// pipeline/runid on the new run's pods.
func TestArgoRunWorkflow_ClonedWorkflowDoesNotKeepPreviousRunID(t *testing.T) {
	tmpl, err := New([]byte(previousRunWorkflow), false)
	require.NoError(t, err)

	execSpec, err := tmpl.RunWorkflow(&model.Run{DisplayName: "new run"}, RunWorkflowOptions{RunId: "current-run"})
	require.NoError(t, err)
	// ResourceManager.CreateRun validates the workflow again before creating it.
	require.NoError(t, execSpec.Validate(false, false))

	wf, ok := execSpec.(*util.Workflow)
	require.True(t, ok)
	assert.Equal(t, "current-run", wf.Labels[util.LabelKeyWorkflowRunId])
	assert.Equal(t, "current-run", wf.Spec.PodMetadata.Labels[util.LabelKeyWorkflowRunId])
	for _, tpl := range wf.Spec.Templates {
		_, has := tpl.Metadata.Labels[util.LabelKeyWorkflowRunId]
		assert.False(t, has, "template %q must not carry a pipeline/runid label, got %v", tpl.Name, tpl.Metadata.Labels)
	}
}

func TestValidateWorkflow_DoesNotMutateTemplates(t *testing.T) {
	wf, err := ValidateWorkflow([]byte(previousRunWorkflow))
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"app": "hello"}, wf.Spec.Templates[0].Metadata.Labels)
}

const legacyPriorityWorkflow = `apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: prio-
spec:
  entrypoint: hello
  podPriority: 0
  templates:
  - name: hello
    priority: 0
    container:
      image: docker/whalesay
`

// Workflows stored before the Argo 3.7 bump may still set the removed integer
// priority fields. They must keep validating (the fields are ignored, as they
// had no effect on clusters with the Priority admission plugin) so existing
// pipeline versions and recurring runs keep working after the upgrade.
func TestValidateWorkflow_AcceptsRemovedPriorityFields(t *testing.T) {
	wf, err := ValidateWorkflow([]byte(legacyPriorityWorkflow))
	require.NoError(t, err)
	assert.Equal(t, "hello", wf.Spec.Templates[0].Name)
}

func TestRemovedPriorityFields(t *testing.T) {
	assert.Equal(t,
		[]string{"spec.podPriority", "spec.templates[hello].priority"},
		removedPriorityFields([]byte(legacyPriorityWorkflow)))
	assert.Empty(t, removedPriorityFields([]byte(previousRunWorkflow)))
}

func TestValidateWorkflow_AcceptsPriorityClassNames(t *testing.T) {
	wf, err := ValidateWorkflow([]byte(`apiVersion: argoproj.io/v1alpha1
kind: Workflow
metadata:
  generateName: prio-
spec:
  entrypoint: hello
  podPriorityClassName: high
  templates:
  - name: hello
    priorityClassName: higher
    container:
      image: docker/whalesay
`))
	require.NoError(t, err)
	assert.Equal(t, "high", wf.Spec.PodPriorityClassName)
	assert.Equal(t, "higher", wf.Spec.Templates[0].PriorityClassName)
}
