
resource "nd_fabric_group_vxlan" "test_resource_fabric_group_vxlan_1" {
  fabric_name                          = "tf-fabric-group-vxlan"
  l2_vni_range                         = "30000-49000"
  l3_vni_range                         = "50000-59000"
  anycast_gateway_mac                  = "2020.0000.00aa"
  multisite_overlay_inter_connect_type = "manual"
}