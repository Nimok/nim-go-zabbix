package zabbix

// ItemInventoryLink is the host inventory field an item fills with its value (`inventory_link`).
// It needs a host with InventoryAuto. Each comment is the name of the inventory field.
type ItemInventoryLink int

const (
	ItemInventoryLinkNone             ItemInventoryLink = 0
	ItemInventoryLinkType             ItemInventoryLink = 1  // type
	ItemInventoryLinkTypeFull         ItemInventoryLink = 2  // type_full
	ItemInventoryLinkName             ItemInventoryLink = 3  // name
	ItemInventoryLinkAlias            ItemInventoryLink = 4  // alias
	ItemInventoryLinkOS               ItemInventoryLink = 5  // os
	ItemInventoryLinkOSFull           ItemInventoryLink = 6  // os_full
	ItemInventoryLinkOSShort          ItemInventoryLink = 7  // os_short
	ItemInventoryLinkSerialNoA        ItemInventoryLink = 8  // serialno_a
	ItemInventoryLinkSerialNoB        ItemInventoryLink = 9  // serialno_b
	ItemInventoryLinkTag              ItemInventoryLink = 10 // tag
	ItemInventoryLinkAssetTag         ItemInventoryLink = 11 // asset_tag
	ItemInventoryLinkMACAddressA      ItemInventoryLink = 12 // macaddress_a
	ItemInventoryLinkMACAddressB      ItemInventoryLink = 13 // macaddress_b
	ItemInventoryLinkHardware         ItemInventoryLink = 14 // hardware
	ItemInventoryLinkHardwareFull     ItemInventoryLink = 15 // hardware_full
	ItemInventoryLinkSoftware         ItemInventoryLink = 16 // software
	ItemInventoryLinkSoftwareFull     ItemInventoryLink = 17 // software_full
	ItemInventoryLinkSoftwareAppA     ItemInventoryLink = 18 // software_app_a
	ItemInventoryLinkSoftwareAppB     ItemInventoryLink = 19 // software_app_b
	ItemInventoryLinkSoftwareAppC     ItemInventoryLink = 20 // software_app_c
	ItemInventoryLinkSoftwareAppD     ItemInventoryLink = 21 // software_app_d
	ItemInventoryLinkSoftwareAppE     ItemInventoryLink = 22 // software_app_e
	ItemInventoryLinkContact          ItemInventoryLink = 23 // contact
	ItemInventoryLinkLocation         ItemInventoryLink = 24 // location
	ItemInventoryLinkLocationLat      ItemInventoryLink = 25 // location_lat
	ItemInventoryLinkLocationLon      ItemInventoryLink = 26 // location_lon
	ItemInventoryLinkNotes            ItemInventoryLink = 27 // notes
	ItemInventoryLinkChassis          ItemInventoryLink = 28 // chassis
	ItemInventoryLinkModel            ItemInventoryLink = 29 // model
	ItemInventoryLinkHWArch           ItemInventoryLink = 30 // hw_arch
	ItemInventoryLinkVendor           ItemInventoryLink = 31 // vendor
	ItemInventoryLinkContractNumber   ItemInventoryLink = 32 // contract_number
	ItemInventoryLinkInstallerName    ItemInventoryLink = 33 // installer_name
	ItemInventoryLinkDeploymentStatus ItemInventoryLink = 34 // deployment_status
	ItemInventoryLinkURLA             ItemInventoryLink = 35 // url_a
	ItemInventoryLinkURLB             ItemInventoryLink = 36 // url_b
	ItemInventoryLinkURLC             ItemInventoryLink = 37 // url_c
	ItemInventoryLinkHostNetworks     ItemInventoryLink = 38 // host_networks
	ItemInventoryLinkHostNetmask      ItemInventoryLink = 39 // host_netmask
	ItemInventoryLinkHostRouter       ItemInventoryLink = 40 // host_router
	ItemInventoryLinkOOBIP            ItemInventoryLink = 41 // oob_ip
	ItemInventoryLinkOOBNetmask       ItemInventoryLink = 42 // oob_netmask
	ItemInventoryLinkOOBRouter        ItemInventoryLink = 43 // oob_router
	ItemInventoryLinkDateHWPurchase   ItemInventoryLink = 44 // date_hw_purchase
	ItemInventoryLinkDateHWInstall    ItemInventoryLink = 45 // date_hw_install
	ItemInventoryLinkDateHWExpiry     ItemInventoryLink = 46 // date_hw_expiry
	ItemInventoryLinkDateHWDecomm     ItemInventoryLink = 47 // date_hw_decomm
	ItemInventoryLinkSiteAddressA     ItemInventoryLink = 48 // site_address_a
	ItemInventoryLinkSiteAddressB     ItemInventoryLink = 49 // site_address_b
	ItemInventoryLinkSiteAddressC     ItemInventoryLink = 50 // site_address_c
	ItemInventoryLinkSiteCity         ItemInventoryLink = 51 // site_city
	ItemInventoryLinkSiteState        ItemInventoryLink = 52 // site_state
	ItemInventoryLinkSiteCountry      ItemInventoryLink = 53 // site_country
	ItemInventoryLinkSiteZIP          ItemInventoryLink = 54 // site_zip
	ItemInventoryLinkSiteRack         ItemInventoryLink = 55 // site_rack
	ItemInventoryLinkSiteNotes        ItemInventoryLink = 56 // site_notes
	ItemInventoryLinkPOC1Name         ItemInventoryLink = 57 // poc_1_name
	ItemInventoryLinkPOC1Email        ItemInventoryLink = 58 // poc_1_email
	ItemInventoryLinkPOC1PhoneA       ItemInventoryLink = 59 // poc_1_phone_a
	ItemInventoryLinkPOC1PhoneB       ItemInventoryLink = 60 // poc_1_phone_b
	ItemInventoryLinkPOC1Cell         ItemInventoryLink = 61 // poc_1_cell
	ItemInventoryLinkPOC1Screen       ItemInventoryLink = 62 // poc_1_screen
	ItemInventoryLinkPOC1Notes        ItemInventoryLink = 63 // poc_1_notes
	ItemInventoryLinkPOC2Name         ItemInventoryLink = 64 // poc_2_name
	ItemInventoryLinkPOC2Email        ItemInventoryLink = 65 // poc_2_email
	ItemInventoryLinkPOC2PhoneA       ItemInventoryLink = 66 // poc_2_phone_a
	ItemInventoryLinkPOC2PhoneB       ItemInventoryLink = 67 // poc_2_phone_b
	ItemInventoryLinkPOC2Cell         ItemInventoryLink = 68 // poc_2_cell
	ItemInventoryLinkPOC2Screen       ItemInventoryLink = 69 // poc_2_screen
	ItemInventoryLinkPOC2Notes        ItemInventoryLink = 70 // poc_2_notes
)
