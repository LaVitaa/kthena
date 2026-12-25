/*
Copyright The Volcano Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller_manager

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"

	controllerutils "github.com/volcano-sh/kthena/pkg/model-serving-controller/utils"
	"github.com/volcano-sh/kthena/test/e2e/utils"
)

// TestModelServingRevisionStatus checks resource-name status references and
// migration of legacy hashes without replacing existing Pods.
func TestModelServingRevisionStatus(t *testing.T) {
	ctx, client, kube := setupControllerManagerE2ETest(t)
	ms := createBasicModelServing("revision-status", 2, 1)
	ms.Spec.SchedulerName = "volcano"
	resources := client.WorkloadV1alpha1().ModelServings(testNamespace)
	t.Cleanup(func() {
		_ = resources.Delete(context.Background(), ms.Name, metav1.DeleteOptions{})
		waitForPodsGone(t, context.Background(), kube, modelServingLabelSelector(ms.Name), 2*time.Minute)
	})
	createAndWaitForModelServing(t, ctx, client, ms)
	current, err := resources.Get(ctx, ms.Name, metav1.GetOptions{})
	require.NoError(t, err)
	require.NotEmpty(t, current.Status.CurrentRevision)
	require.Equal(t, current.Status.CurrentRevision, current.Status.UpdateRevision)
	for _, name := range []string{current.Status.CurrentRevision, current.Status.UpdateRevision} {
		revision, err := kube.AppsV1().ControllerRevisions(testNamespace).Get(ctx, name, metav1.GetOptions{})
		require.NoError(t, err)
		assert.Equal(t, current.UID, revision.OwnerReferences[0].UID)
	}
	pods, err := kube.CoreV1().Pods(testNamespace).List(ctx, metav1.ListOptions{LabelSelector: modelServingLabelSelector(ms.Name)})
	require.NoError(t, err)
	require.Len(t, pods.Items, 2)
	original := map[string]types.UID{}
	for _, pod := range pods.Items {
		original[pod.Name] = pod.UID
	}
	hash := controllerutils.ParseStatusRevision(current.Status.CurrentRevision)
	patch, err := json.Marshal(map[string]interface{}{"status": map[string]string{"currentRevision": hash, "updateRevision": hash}})
	require.NoError(t, err)
	_, err = resources.Patch(ctx, ms.Name, types.MergePatchType, patch, metav1.PatchOptions{}, "status")
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		updated, err := resources.Get(ctx, ms.Name, metav1.GetOptions{})
		return err == nil && updated.Status.CurrentRevision == current.Status.CurrentRevision && updated.Status.UpdateRevision == current.Status.UpdateRevision
	}, time.Minute, time.Second)
	after, err := kube.CoreV1().Pods(testNamespace).List(ctx, metav1.ListOptions{LabelSelector: modelServingLabelSelector(ms.Name)})
	require.NoError(t, err)
	actual := map[string]types.UID{}
	for _, pod := range after.Items {
		actual[pod.Name] = pod.UID
	}
	assert.Equal(t, original, actual)
	utils.WaitForModelServingReady(t, ctx, client, testNamespace, ms.Name)
}
