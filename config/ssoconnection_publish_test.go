package config

import (
	"context"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpresource "github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	tjresource "github.com/crossplane/upjet/v2/pkg/resource"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	clientfake "sigs.k8s.io/controller-runtime/pkg/client/fake"

	apiscluster "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster"
	clusterv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster/castai/v1alpha1"
	apisnamespaced "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced"
	namespacedv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/namespaced/castai/v1alpha1"
)

// Publishing connection details applies them to the connection secret as a
// JSON merge patch, so keys that the details do not carry keep their stored
// value. That is what keeps the sync auth token in the secret across provider
// restarts: the token is not part of the connection details mapping, so the
// stale (empty) state publishes nothing for it. This pins the preservation
// end to end, from Upjet's connection details to the applied secret, for both
// scopes and their publishers.
func TestSSOConnectionPublishedDetailsKeepStoredToken(t *testing.T) {
	const (
		tokenKey = "attribute.sync_auth_token"
		stored   = "token-1"
		issued   = "token-2"
	)

	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := apiscluster.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	if err := apisnamespaced.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}

	existingSecret := func(namespace, name string) *corev1.Secret {
		return &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name},
			// As the publisher itself would have created it.
			Type: xpresource.SecretTypeConnection,
			Data: map[string][]byte{tokenKey: []byte(stored)},
		}
	}
	assertToken := func(t *testing.T, kube client.Client, namespace, name, want string) {
		t.Helper()
		s := &corev1.Secret{}
		if err := kube.Get(context.Background(), client.ObjectKey{Namespace: namespace, Name: name}, s); err != nil {
			t.Fatal(err)
		}
		if got := string(s.Data[tokenKey]); got != want {
			t.Errorf("stored %s = %q, want %q", tokenKey, got, want)
		}
	}

	t.Run(testCluster, func(t *testing.T) {
		kube := clientfake.NewClientBuilder().WithScheme(scheme).WithObjects(existingSecret("ns", "conn")).Build()
		mr := &clusterv1alpha1.SSOConnection{}
		mr.SetUID("uid-1")
		mr.SetWriteConnectionSecretToReference(&xpv2.SecretReference{Name: "conn", Namespace: "ns"})
		publisher := managed.NewAPISecretPublisher(kube, scheme)

		// After a restart the state (rebuilt from status.atProvider) holds an
		// empty token, and the connection details carry no token at all.
		details, err := tjresource.GetConnectionDetails(map[string]any{testSyncAuthToken: ""}, mr, GetProvider(false).Resources["castai_sso_connection"])
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := details[tokenKey]; ok {
			t.Fatalf("restart details publish %s, want it absent", tokenKey)
		}
		if _, err := publisher.PublishConnection(context.Background(), mr, details); err != nil {
			t.Fatal(err)
		}
		assertToken(t, kube, "ns", "conn", stored)

		// While the state still holds a token (e.g. right after Create), it is
		// published and replaces the stored value.
		details, err = tjresource.GetConnectionDetails(map[string]any{testSyncAuthToken: issued}, mr, GetProvider(false).Resources["castai_sso_connection"])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := publisher.PublishConnection(context.Background(), mr, details); err != nil {
			t.Fatal(err)
		}
		assertToken(t, kube, "ns", "conn", issued)

		// For the record: publishing an empty token overwrites the stored one.
		// This is what the generated connection details mapping did on every
		// observe after a restart, which is why the token must stay out of it.
		if _, err := publisher.PublishConnection(context.Background(), mr, managed.ConnectionDetails{tokenKey: []byte("")}); err != nil {
			t.Fatal(err)
		}
		assertToken(t, kube, "ns", "conn", "")
	})

	t.Run(testNamespaced, func(t *testing.T) {
		kube := clientfake.NewClientBuilder().WithScheme(scheme).WithObjects(existingSecret("team-a", "conn")).Build()
		mr := &namespacedv1alpha1.SSOConnection{}
		mr.SetUID("uid-1")
		mr.SetNamespace("team-a")
		mr.SetWriteConnectionSecretToReference(&xpv2.LocalSecretReference{Name: "conn"})
		publisher := managed.NewAPILocalSecretPublisher(kube, scheme)

		details, err := tjresource.GetConnectionDetails(map[string]any{testSyncAuthToken: ""}, mr, GetProviderNamespaced(false).Resources["castai_sso_connection"])
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := details[tokenKey]; ok {
			t.Fatalf("restart details publish %s, want it absent", tokenKey)
		}
		if _, err := publisher.PublishConnection(context.Background(), mr, details); err != nil {
			t.Fatal(err)
		}
		assertToken(t, kube, "team-a", "conn", stored)

		details, err = tjresource.GetConnectionDetails(map[string]any{testSyncAuthToken: issued}, mr, GetProviderNamespaced(false).Resources["castai_sso_connection"])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := publisher.PublishConnection(context.Background(), mr, details); err != nil {
			t.Fatal(err)
		}
		assertToken(t, kube, "team-a", "conn", issued)
	})
}
