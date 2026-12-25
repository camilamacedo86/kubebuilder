/*
Copyright 2026 The Kubernetes authors.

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

package foopolicy

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	foopolicyv1 "sigs.k8s.io/kubebuilder/testdata/project-v4-multigroup/api/foo.policy/v1"
)

var _ = Describe("HealthCheckPolicy Controller", func() {
	Context("When reconciling a resource", func() {
		ctx := context.Background()
		var typeNamespacedName types.NamespacedName

		BeforeEach(func() {
			const (
				resourceNamePrefix = "test-resource-"
				resourceNamespace  = "default"
			)

			By("creating the custom resource for the Kind HealthCheckPolicy")
			resource := &foopolicyv1.HealthCheckPolicy{
				ObjectMeta: metav1.ObjectMeta{
					GenerateName: resourceNamePrefix,
				},
				// TODO(user): Specify other spec details if needed.
			}
			namespaced, err := k8sClient.IsObjectNamespaced(resource)
			Expect(err).NotTo(HaveOccurred(),
				"If the HealthCheckPolicy CRD is missing, run 'make manifests' to generate it in config/crd/bases.")

			if namespaced {
				resource.Namespace = resourceNamespace
			}
			k8sClient.Scheme().Default(resource)
			Expect(k8sClient.Create(ctx, resource)).To(Succeed())
			typeNamespacedName = types.NamespacedName{Name: resource.Name, Namespace: resource.Namespace}

			DeferCleanup(func() {
				// TODO(user): Remove any finalizers and delete dependent resources as needed.
				Expect(k8sClient.Delete(ctx, resource)).To(Or(Succeed(), Satisfy(errors.IsNotFound)))
			})
		})
		It("should successfully reconcile the resource", func() {
			By("Reconciling the created resource")
			controllerReconciler := &HealthCheckPolicyReconciler{
				Client: k8sClient,
				Scheme: k8sClient.Scheme(),
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())
			// TODO(user): Add more specific assertions depending on your controller's reconciliation logic.
			// Example: If you expect a certain status condition after reconciliation, verify it here.
		})
	})
})
