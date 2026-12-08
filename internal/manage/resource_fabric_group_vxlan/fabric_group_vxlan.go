// Copyright (c) 2026 Cisco Systems, Inc. and its affiliates
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0

package resource_fabric_group_vxlan

import (
	"context"
	"fmt"
	"strings"

	"terraform-provider-nd/internal/manage"
	"terraform-provider-nd/internal/manage/resource_fabric_common"
	"terraform-provider-nd/internal/registry"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const ModuleKey = "manage"

var (
	_ resource.Resource                = &fabricGroupVxlanResource{}
	_ resource.ResourceWithConfigure   = &fabricGroupVxlanResource{}
	_ resource.ResourceWithImportState = &fabricGroupVxlanResource{}
)

func NewFabricGroupVxlanResource() resource.Resource {
	return &fabricGroupVxlanResource{}
}

type fabricGroupVxlanResource struct {
	manageClient *manage.NexusDashboardManage
}

func (r *fabricGroupVxlanResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_fabric_group_vxlan"
}

func (r *fabricGroupVxlanResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = FabricGroupVxlanResourceSchema(ctx)
}

func (r *fabricGroupVxlanResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(registry.ClientProvider)
	if !ok {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected registry.ClientProvider, got %T.", req.ProviderData))
		return
	}
	module := client.GetModule(ModuleKey)
	manageClient, ok := module.(*manage.NexusDashboardManage)
	if !ok || manageClient == nil || manageClient.ApiClient == nil {
		resp.Diagnostics.AddError("Manage Module Not Available", "The provider must configure the manage module and its API client before using fabric groups.")
		return
	}
	r.manageClient = manageClient
	tflog.Debug(ctx, "Configured fabric_group_vxlan resource")
}

func (r *fabricGroupVxlanResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan FabricGroupVxlanModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() || !r.configured(&resp.Diagnostics) {
		return
	}
	resp.Diagnostics.Append(plan.validateWrite(ctx)...)
	if resp.Diagnostics.HasError() {
		return
	}
	plan.Id = plan.FabricName
	tflog.Debug(ctx, "Creating VXLAN fabric group", map[string]interface{}{"fabric_name": plan.FabricName.ValueString()})
	model := fabricGroupModel{FabricGroupVxlanModel: &plan, writing: true}
	var writeDiags diag.Diagnostics
	resource_fabric_common.RscCreateFabric(ctx, r.manageClient.ApiClient, &writeDiags, &model)
	appendFabricGroupWriteDiagnostics(&resp.Diagnostics, writeDiags)
	if !model.createAccepted {
		return
	}
	if resp.Diagnostics.HasError() {
		// Keep the identity and known configuration of an accepted create if
		// its follow-up read fails. Terraform state cannot contain unknowns.
		idPath := tftypes.NewAttributePath().WithAttributeName("id")
		partialState, err := tftypes.Transform(req.Plan.Raw, func(path *tftypes.AttributePath, value tftypes.Value) (tftypes.Value, error) {
			if path.Equal(idPath) {
				return tftypes.NewValue(tftypes.String, plan.FabricName.ValueString()), nil
			}
			if !value.IsKnown() {
				return tftypes.NewValue(value.Type(), nil), nil
			}
			return value, nil
		})
		if err != nil {
			resp.Diagnostics.AddError("Error Saving Fabric Group State", "Could not preserve the configuration of the accepted create.")
			return
		}
		resp.State.Raw = partialState
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if !resp.Diagnostics.HasError() {
		tflog.Debug(ctx, "Created VXLAN fabric group", map[string]interface{}{"fabric_name": plan.FabricName.ValueString()})
	}
}

func (r *fabricGroupVxlanResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state FabricGroupVxlanModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !r.configured(&resp.Diagnostics) {
		return
	}
	model := fabricGroupModel{FabricGroupVxlanModel: &state}
	found := resource_fabric_common.RscGetFabric(ctx, r.manageClient.ApiClient, &resp.Diagnostics, &model)
	if resp.Diagnostics.HasError() {
		return
	}
	if !found {
		tflog.Warn(ctx, "Fabric group no longer exists; removing it from state", map[string]interface{}{"fabric_name": state.GetFabricName()})
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *fabricGroupVxlanResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state FabricGroupVxlanModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !r.configured(&resp.Diagnostics) {
		return
	}
	if plan.FabricName.ValueString() != state.GetFabricName() {
		resp.Diagnostics.AddError("Fabric Group Rename Requires Replacement", "Changing fabric_name requires replacement of the fabric group.")
		return
	}
	resp.Diagnostics.Append(plan.validateWrite(ctx)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.readFabricGroupIdentity(ctx, &resp.Diagnostics, &state) {
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.AddError("Error Updating Fabric Group", fmt.Sprintf("Fabric group %q no longer exists. Refresh Terraform state before applying again.", state.GetFabricName()))
		}
		return
	}
	plan.Id = plan.FabricName
	model := fabricGroupModel{FabricGroupVxlanModel: &plan, writing: true}
	tflog.Debug(ctx, "Updating VXLAN fabric group", map[string]interface{}{"fabric_name": plan.FabricName.ValueString()})
	var writeDiags diag.Diagnostics
	resource_fabric_common.RscUpdateFabric(ctx, r.manageClient.ApiClient, &writeDiags, &model)
	appendFabricGroupWriteDiagnostics(&resp.Diagnostics, writeDiags)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	if !resp.Diagnostics.HasError() {
		tflog.Debug(ctx, "Updated VXLAN fabric group", map[string]interface{}{"fabric_name": plan.FabricName.ValueString()})
	}
}

func (r *fabricGroupVxlanResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state FabricGroupVxlanModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !r.configured(&resp.Diagnostics) {
		return
	}
	if !r.readFabricGroupIdentity(ctx, &resp.Diagnostics, &state) {
		return
	}
	resource_fabric_common.RscDeleteFabric(ctx, r.manageClient.ApiClient, &resp.Diagnostics, &state)
}

func (r *fabricGroupVxlanResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !r.configured(&resp.Diagnostics) {
		return
	}
	if strings.TrimSpace(req.ID) == "" {
		resp.Diagnostics.AddError("Invalid Fabric Group Import ID", "Import requires the non-empty fabric-group name.")
		return
	}
	state := FabricGroupVxlanModel{Id: types.StringValue(req.ID), FabricName: types.StringValue(req.ID)}
	// Import hydrates optional backup settings too. The CloudSec and BGP keys are
	// left unset on import.
	model := fabricGroupModel{FabricGroupVxlanModel: &state}
	if !resource_fabric_common.RscGetFabric(ctx, r.manageClient.ApiClient, &resp.Diagnostics, &model) {
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.AddError("Error Importing Fabric Group", fmt.Sprintf("Fabric group %q was not found.", req.ID))
		}
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	if !resp.Diagnostics.HasError() {
		tflog.Debug(ctx, "Imported VXLAN fabric group", map[string]interface{}{"fabric_name": req.ID})
	}
}

// Check the remote category, type, and name before updating or deleting by name.
func (r *fabricGroupVxlanResource) readFabricGroupIdentity(ctx context.Context, diags *diag.Diagnostics, state *FabricGroupVxlanModel) bool {
	model := fabricGroupModel{FabricGroupVxlanModel: state, identityOnly: true}
	return resource_fabric_common.RscGetFabric(ctx, r.manageClient.ApiClient, diags, &model)
}

func appendFabricGroupWriteDiagnostics(target *diag.Diagnostics, source diag.Diagnostics) {
	for _, d := range source {
		if d.Severity() == diag.SeverityError && (d.Summary() == "Error Creating Fabric" || d.Summary() == "Error Updating Fabric") {
			target.AddError("Error Writing Fabric Group", d.Detail())
			continue
		}
		target.Append(d)
	}
}

func (r *fabricGroupVxlanResource) configured(dg *diag.Diagnostics) bool {
	if r.manageClient == nil || r.manageClient.ApiClient == nil {
		dg.AddError("Manage Client Not Configured", "Configure the manage provider module before using fabric_group_vxlan.")
		return false
	}
	return true
}
