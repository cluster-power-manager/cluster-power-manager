//go:build envtest

/*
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
package controllers

import (
	"context"
	"testing"

	powerv1alpha1 "github.com/cluster-power-manager/cluster-power-manager/api/v1alpha1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func newTestPowerConfig(name string) *powerv1alpha1.PowerConfig {
	return &powerv1alpha1.PowerConfig{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: powerv1alpha1.PowerConfigSpec{
			PowerNodeSelector: map[string]string{"singleton-test": "true"},
		},
	}
}

// TestEnvTest_PowerConfig_Singleton verifies that the API server enforces a single,
// cluster-scoped PowerConfig: only the name "power-config" is accepted (CRD CEL rule),
// and because cluster-scoped names are unique a second one cannot be created.
func TestEnvTest_PowerConfig_Singleton(t *testing.T) {
	ctx := context.TODO()
	cl := envTestClient

	// A PowerConfig with any other name is rejected by the CRD validation rule.
	err := cl.Create(ctx, newTestPowerConfig("other-config"))
	require.Error(t, err)
	assert.True(t, apierrors.IsInvalid(err), "expected Invalid error, got %v", err)
	assert.ErrorContains(t, err, "must be named 'power-config'")

	// The allowed name is accepted and the object is cluster-scoped.
	cfg := newTestPowerConfig(powerv1alpha1.PowerConfigName)
	require.NoError(t, cl.Create(ctx, cfg))
	t.Cleanup(func() { _ = client.IgnoreNotFound(cl.Delete(ctx, cfg)) })
	assert.Empty(t, cfg.Namespace, "PowerConfig should be cluster-scoped")

	// A second PowerConfig cannot be created.
	err = cl.Create(ctx, newTestPowerConfig(powerv1alpha1.PowerConfigName))
	require.Error(t, err)
	assert.True(t, apierrors.IsAlreadyExists(err), "expected AlreadyExists error, got %v", err)

	// Renaming is impossible in Kubernetes, so the only remaining PowerConfig is the original.
	list := &powerv1alpha1.PowerConfigList{}
	require.NoError(t, cl.List(ctx, list))
	require.Len(t, list.Items, 1)
	assert.Equal(t, powerv1alpha1.PowerConfigName, list.Items[0].Name)
}
