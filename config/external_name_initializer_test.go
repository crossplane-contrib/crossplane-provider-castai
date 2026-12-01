/*
Copyright 2026 The Crossplane Authors.
*/

package config

import (
	"context"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	apiscluster "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster"
	clusterv1alpha1 "github.com/crossplane-contrib/crossplane-provider-castai/apis/cluster/castai/v1alpha1"
)

func TestPersistExternalName(t *testing.T) {
	id := "11111111-2222-3333-4444-555555555555"
	cases := map[string]struct {
		externalName string
		statusID     *string
		want         string
	}{
		"SavesTheIDFromTheStatus": {
			statusID: &id,
			want:     id,
		},
		"KeepsAnExternalNameThatIsSet": {
			externalName: "set-by-the-user",
			statusID:     &id,
			want:         "set-by-the-user",
		},
		"NothingToSaveBeforeTheFirstObservation": {
			want: "",
		},
	}
	scheme := runtime.NewScheme()
	if err := apiscluster.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			mr := &clusterv1alpha1.EksClusterId{ObjectMeta: metav1.ObjectMeta{Name: "mr", UID: types.UID("mr")}}
			if tc.externalName != "" {
				meta.SetExternalName(mr, tc.externalName)
			}
			mr.Status.AtProvider.ID = tc.statusID
			kube := fake.NewClientBuilder().WithScheme(scheme).WithObjects(mr).WithStatusSubresource(mr).Build()

			if err := persistExternalName(kube).Initialize(context.Background(), mr); err != nil {
				t.Fatalf("Initialize(...): %v", err)
			}
			saved := &clusterv1alpha1.EksClusterId{}
			if err := kube.Get(context.Background(), types.NamespacedName{Name: "mr"}, saved); err != nil {
				t.Fatal(err)
			}
			if got := meta.GetExternalName(saved); got != tc.want {
				t.Errorf("saved external name: want %q, got %q", tc.want, got)
			}
		})
	}
}
