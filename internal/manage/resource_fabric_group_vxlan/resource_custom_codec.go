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
	"encoding/json"
	"fmt"

	"terraform-provider-nd/internal/common/ndapi"
	"terraform-provider-nd/internal/manage/resource_fabric_common"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
)

const (
	fabricGroupCategory = "fabricGroup"
	fabricGroupType     = "vxlan"
)

var (
	_ resource_fabric_common.FabricModel      = (*fabricGroupModel)(nil)
	_ resource_fabric_common.FabricPreMarshal = (*FabricGroupVxlanModel)(nil)
)

// fabricGroupModel adapts the generated model to shared fabric CRUD.
type fabricGroupModel struct {
	*FabricGroupVxlanModel
	identityOnly   bool
	writing        bool
	createAccepted bool
}

func (v *FabricGroupVxlanModel) GetFabricName() string {
	if name := v.Id.ValueString(); name != "" {
		return name
	}
	return v.FabricName.ValueString()
}

func (v *FabricGroupVxlanModel) GetFabricType() string {
	return fabricGroupType
}

func (v *FabricGroupVxlanModel) PreMarshal(_ context.Context, data *resource_fabric_common.NDFCFabricCommonModel) {
	data.Category = fabricGroupCategory
	data.Management.FabricType = fabricGroupType
	data.Management.SecurityGroupStatus = ""
}

func (v *FabricGroupVxlanModel) FabricAPIOptions() *ndapi.APIOptions {
	return &ndapi.APIOptions{DisablePayloadLog: true}
}

func (v *FabricGroupVxlanModel) validateWrite(ctx context.Context) diag.Diagnostics {
	var diags diag.Diagnostics
	servers := v.RouteServerCollection
	serverPath := path.Root("route_server_collection")
	if v.MultisiteOverlayInterConnectType.ValueString() == "routeServer" && len(servers.Elements()) == 0 {
		diags.AddAttributeError(serverPath, "Missing Route Server", "Configure at least one route server when multisite_overlay_inter_connect_type is routeServer.")
		return diags
	}
	if !servers.IsNull() && !servers.IsUnknown() {
		// The generated write codec panics if conversion fails.
		var entries []RouteServerCollectionValue
		diags.Append(servers.ElementsAs(ctx, &entries, false)...)
	}
	return diags
}

// MarshalFabricPayload projects the shared model into the fabric group request.
func (v *FabricGroupVxlanModel) MarshalFabricPayload(data *resource_fabric_common.NDFCFabricCommonModel) ([]byte, error) {
	encoded, err := json.Marshal(data.Management)
	if err != nil {
		return nil, fmt.Errorf("could not encode VXLAN fabric group management settings")
	}
	var management map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &management); err != nil {
		return nil, fmt.Errorf("could not decode the generated VXLAN fabric group request")
	}
	// Unset struct-valued fields from the shared model serialize as empty objects.
	for name, value := range management {
		if string(value) == "{}" {
			delete(management, name)
		}
	}
	return json.Marshal(struct {
		Name       string                     `json:"name"`
		Category   string                     `json:"category"`
		Management map[string]json.RawMessage `json:"management"`
	}{Name: data.FabricName, Category: data.Category, Management: management})
}

func (v *fabricGroupModel) OnFabricCreateAccepted() {
	v.createAccepted = true
}

func (v *fabricGroupModel) SetModelData(data *resource_fabric_common.NDFCFabricCommonModel) diag.Diagnostics {
	var diags diag.Diagnostics
	if data == nil {
		diags.AddError("Invalid Fabric Group Response", "The API returned no fabric group model.")
		return diags
	}
	if data.Category != fabricGroupCategory || data.Management.FabricType != fabricGroupType {
		diags.AddError("Invalid Fabric Group Response", fmt.Sprintf("Object %q must have category fabricGroup and management.type vxlan.", v.GetFabricName()))
		return diags
	}
	if data.FabricName == "" || data.FabricName != v.GetFabricName() {
		diags.AddError("Invalid Fabric Group Response", fmt.Sprintf("The returned fabric group name does not match the requested name %q.", v.GetFabricName()))
		return diags
	}
	if v.identityOnly {
		return diags
	}
	if data.Management.SecurityGroupTag != nil {
		mode, ok := data.Management.SecurityGroupTag.(string)
		if !ok || (mode != "off" && mode != "loose" && mode != "strict") {
			diags.AddError("Invalid Fabric Group Response", "securityGroupTag must be the string off, loose, or strict for a VXLAN fabric group.")
			return diags
		}
	}

	// The API may omit, mask, or re-encrypt these keys.
	data.Management.MultisiteInterConnectBgpKey = ""
	data.Management.CloudSecKey = ""
	var current FabricGroupVxlanModel
	diags.Append(current.SetModelData(data)...)
	if diags.HasError() {
		return diags
	}
	current.Id = current.FabricName
	current.MultisiteInterConnectBgpKey = v.MultisiteInterConnectBgpKey
	current.CloudSecKey = v.CloudSecKey

	if len(data.Management.RouteServerCollection) == 0 && !v.RouteServerCollection.IsUnknown() && len(v.RouteServerCollection.Elements()) == 0 {
		current.RouteServerCollection = v.RouteServerCollection
	}
	// Keep omitted optional-only settings null on writes. A GET can echo
	// disabled backup defaults for groups that have no backup configured.
	if v.writing && v.RouteServerCollection.IsNull() {
		current.RouteServerCollection = v.RouteServerCollection
	}
	if v.writing || !current.ScheduledBackup.ValueBool() {
		if v.ScheduledBackup.IsNull() {
			current.ScheduledBackup = v.ScheduledBackup
		}
		if v.ScheduledBackupTime.IsNull() {
			current.ScheduledBackupTime = v.ScheduledBackupTime
		}
	}

	*v.FabricGroupVxlanModel = current
	return diags
}
