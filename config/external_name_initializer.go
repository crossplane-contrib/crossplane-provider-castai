/*
Copyright 2026 The Crossplane Authors.
*/

package config

import (
	"context"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/managed"
	xpresource "github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	tjresource "github.com/crossplane/upjet/v2/pkg/resource"
	"github.com/pkg/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

const (
	errGetObservation   = "cannot read the observation to restore the external name"
	errSaveExternalName = "cannot save the external name"
)

// persistExternalName returns an initializer that copies the CAST AI ID from
// status.atProvider.id into the external-name annotation while the
// annotation is still empty, and saves it.
//
// Upjet learns the ID of a new resource in the first observation after its
// asynchronous create, and reports the new external name as a late
// initialization. crossplane-runtime only saves late initializations when
// the management policies include LateInitialize, so with policies such as
// [Observe, Create, Update, Delete] the external name was never saved, and
// the resource was created again after every provider restart. The
// observation in the status is saved whatever the policies are, so the ID is
// taken from there on the next reconcile. Every kind of this provider uses
// the Terraform ID as its external name (see ExternalNameConfigs).
func persistExternalName(c client.Client) managed.Initializer {
	return managed.InitializerFn(func(ctx context.Context, mg xpresource.Managed) error {
		if meta.GetExternalName(mg) != "" {
			return nil
		}
		tr, ok := mg.(tjresource.Terraformed)
		if !ok {
			return nil
		}
		obs, err := tr.GetObservation()
		if err != nil {
			return errors.Wrap(err, errGetObservation)
		}
		id, _ := obs["id"].(string)
		if id == "" {
			return nil
		}
		meta.SetExternalName(mg, id)
		return errors.Wrap(c.Update(ctx, mg), errSaveExternalName)
	})
}
