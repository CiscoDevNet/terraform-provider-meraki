resource "meraki_switch_ports" "example" {
  serial          = "1234-ABCD-1234"
  organization_id = "123456"
  items = [{
    port_id              = "1"
    access_policy_number = 2
    access_policy_type   = "Custom access policy"
    allowed_vlans        = "1,3,5-10"
    dai_trusted          = false
    enabled              = true
    isolation_enabled    = false
    link_negotiation     = "Auto negotiate"
    name                 = "My switch port"
    poe_enabled          = false
    rstp_enabled         = true
    stp_guard            = "disabled"
    type                 = "access"
    udld                 = "Alert only"
    vlan                 = 10
    voice_vlan           = 20
    profile_enabled      = false
    tags                 = ["tag1"]
  }]
}
