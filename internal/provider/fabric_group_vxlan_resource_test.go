// Copyright (c) 2026 Cisco Systems, Inc. and its affiliates
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"fmt"
	"os"
	"regexp"
	"testing"

	"terraform-provider-nd/internal/manage/resource_fabric_common"
	helper "terraform-provider-nd/internal/provider/testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func fabricGroupVxlanConfigArgs(t *testing.T) map[string]string {
	t.Helper()
	if os.Getenv(resource.EnvTfAcc) == "" {
		t.Skip("Acceptance tests require TF_ACC")
	}
	cfg := helper.GetConfig("global")
	return map[string]string{
		"RscType":  "nd_fabric_group_vxlan",
		"RscName":  "fabric_group_test",
		"User":     cfg.ND.User,
		"Password": cfg.ND.Password,
		"Host":     cfg.ND.URL,
		"Insecure": cfg.ND.Insecure,
	}
}

func TestAccFabricGroupVxlanResourceLifecycle(t *testing.T) {
	const address = "nd_fabric_group_vxlan.fabric_group_test"
	cfg := fabricGroupVxlanConfigArgs(t)
	name := fmt.Sprintf("tf_fg_vxlan_%s", acctest.RandStringFromCharSet(5, acctest.CharSetAlpha))
	minimal := &resource_fabric_common.NDFCFabricCommonModel{FabricName: name}
	updated := *minimal
	delayRestore := int64(321)
	updated.Management.MultisiteDelayRestore = &delayRestore
	updated.Management.SecurityGroupTag = "off"
	var rendered *string
	s1 := &helper.StepInfo{}
	s2 := &helper.StepInfo{}
	s3 := &helper.StepInfo{}
	s4 := &helper.StepInfo{}
	s5 := &helper.StepInfo{}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t, "global") },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: func() string {
					s1.Index = 1
					s1.Name = t.Name() + " - Create a VXLAN fabric group with its name"
					helper.GetTFConfigWithSingleResource(s1.Name, cfg, []interface{}{helper.FabricGroupVxlanResource(minimal)}, &rendered)
					s1.Cfg = *rendered
					return s1.Cfg
				}(),
				PreConfig: func() { helper.LogStep(t, s1.Index, s1.Name, s1.Cfg) },
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "id", name),
					resource.TestCheckResourceAttr(address, "fabric_name", name),
				),
			},
			{
				Config:   s1.Cfg,
				PlanOnly: true,
				PreConfig: func() {
					s2.Index = 2
					s2.Name = t.Name() + " - Verify an empty plan after create"
					s2.Cfg = s1.Cfg
					helper.LogStep(t, s2.Index, s2.Name, s2.Cfg)
				},
			},
			{
				Config: func() string {
					s3.Index = 3
					s3.Name = t.Name() + " - Update the convergence delay and set security groups to off"
					helper.GetTFConfigWithSingleResource(s3.Name, cfg, []interface{}{helper.FabricGroupVxlanResource(&updated)}, &rendered)
					s3.Cfg = *rendered
					return s3.Cfg
				}(),
				PreConfig: func() { helper.LogStep(t, s3.Index, s3.Name, s3.Cfg) },
				Check: resource.ComposeTestCheckFunc(
					FabricGroupVxlanModelHelperStateCheck(address, updated, path.Empty())...,
				),
			},
			{
				PreConfig: func() {
					s4.Index = 4
					s4.Name = t.Name() + " - Import the VXLAN fabric group by name"
					s4.Cfg = s3.Cfg
					helper.LogStep(t, s4.Index, s4.Name, s4.Cfg)
				},
				ResourceName:                         address,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        name,
				ImportStateVerifyIdentifierAttribute: "fabric_name",
			},
			{
				Config:   s3.Cfg,
				PlanOnly: true,
				PreConfig: func() {
					s5.Index = 5
					s5.Name = t.Name() + " - Verify an empty plan after import"
					s5.Cfg = s3.Cfg
					helper.LogStep(t, s5.Index, s5.Name, s5.Cfg)
				},
			},
		},
	})
}

func TestAccFabricGroupVxlanResourceValidation(t *testing.T) {
	cfg := fabricGroupVxlanConfigArgs(t)
	invalid := &resource_fabric_common.NDFCFabricCommonModel{FabricName: "tf_fg_invalid_mac"}
	invalid.Management.AnycastGatewayMac = "invalid-mac"
	var rendered *string
	step := &helper.StepInfo{}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t, "global") },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: func() string {
					step.Index = 1
					step.Name = t.Name() + " - Reject an invalid anycast gateway MAC"
					helper.GetTFConfigWithSingleResource(step.Name, cfg, []interface{}{helper.FabricGroupVxlanResource(invalid)}, &rendered)
					step.Cfg = *rendered
					return step.Cfg
				}(),
				PreConfig:   func() { helper.LogStep(t, step.Index, step.Name, step.Cfg) },
				ExpectError: regexp.MustCompile(`(?s)anycast_gateway_mac.*must be a MAC address.*xxxx\.xxxx\.xxxx`),
			},
		},
	})
}
