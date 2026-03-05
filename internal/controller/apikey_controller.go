/*
Copyright 2026.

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

package controller

import (
	"context"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"

	appsv1alpha1 "github.com/tscrond/apikey-operator/api/v1alpha1"
)

// APIKeyReconciler reconciles a APIKey object
type APIKeyReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

const (
	typeAvailableApiKey   = "Available"
	typeProgressingApiKey = "Progressing"
	typeDegradedApiKey    = "Degraded"
)

// +kubebuilder:rbac:groups=apps.tscrond.com,resources=apikeys,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=apps.tscrond.com,resources=apikeys/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=apps.tscrond.com,resources=apikeys/finalizers,verbs=update

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the APIKey object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.23.1/pkg/reconcile
func (r *APIKeyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var apiKey appsv1alpha1.APIKey
	if err := r.Get(ctx, req.NamespacedName, &apiKey); err != nil {
		if apierrors.IsNotFound(err) {
			log.Info("ApiKey resource not found, ignoring...")
			return ctrl.Result{}, nil
		}
		log.Error(err, "failed to get ApiKey")
		return ctrl.Result{}, err
	}

	if len(apiKey.Status.Conditions) == 0 {
		meta.SetStatusCondition(
			&apiKey.Status.Conditions,
			metav1.Condition{
				Type:    typeProgressingApiKey,
				Status:  metav1.ConditionUnknown,
				Reason:  "Reconciling",
				Message: "Starting reconcilliation",
			},
		)
		if err := r.Status().Update(ctx, &apiKey); err != nil {
			log.Error(err, "failed to update ApiKey status")
		}
		if err := r.Get(ctx, req.NamespacedName, &apiKey); err != nil {
			log.Error(err, "failed to re-fetch ApiKey")
		}
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *APIKeyReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&appsv1alpha1.APIKey{}).
		Named("apikey").
		Complete(r)
}
