package edgelocation

import "testing"

func TestRejectWriteOnlyCredentials(t *testing.T) {
	cases := map[string]struct {
		params  map[string]any
		wantErr bool
	}{
		"NoCloudBlock": {
			params: map[string]any{"name": "edge", "custom": map[string]any{}},
		},
		"AWSRole": {
			params: map[string]any{blockAWS: map[string]any{"account_id": "123456789012", "role_arn": "arn:aws:iam::123456789012:role/castai"}},
		},
		"AWSUnsetWriteOnlyValues": {
			params: map[string]any{blockAWS: map[string]any{"access_key_id_wo": nil, "secret_access_key_wo": nil}},
		},
		"AWSSecretNotResolvedYet": {
			// What Upjet passes when the referenced secret or key is missing.
			params:  map[string]any{blockAWS: map[string]any{"access_key_id_wo": "", "secret_access_key_wo": ""}},
			wantErr: true,
		},
		"AWSStaticKeys": {
			params:  map[string]any{blockAWS: map[string]any{"access_key_id_wo": "AKIA", "secret_access_key_wo": "secret"}},
			wantErr: true,
		},
		"GCPImpersonation": {
			params: map[string]any{blockGCP: map[string]any{"project_id": "p", "target_service_account_email": "sa@p.iam.gserviceaccount.com"}},
		},
		"GCPServiceAccountKey": {
			params:  map[string]any{blockGCP: map[string]any{"client_service_account_json_base64_wo": "e30="}},
			wantErr: true,
		},
		"OCI": {
			params:  map[string]any{blockOCI: map[string]any{"tenancy_id": "t"}},
			wantErr: true,
		},
		"Nebius": {
			params: map[string]any{"nebius": map[string]any{"parent_id": "p"}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := rejectWriteOnlyCredentials(nil, tc.params)
			if (err != nil) != tc.wantErr {
				t.Errorf("rejectWriteOnlyCredentials(...): wantErr=%t, got %v", tc.wantErr, err)
			}
		})
	}
}
