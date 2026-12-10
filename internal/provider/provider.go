// Copyright © 2024 Cisco Systems, Inc. and its affiliates.
// All rights reserved.
//
// Licensed under the Mozilla Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://mozilla.org/MPL/2.0/
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: MPL-2.0

package provider

// Section below is generated&owned by "gen/generator.go". //template:begin provider
import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/netascode/go-meraki"
)

// Ensure provider defined types fully satisfy framework interfaces
var _ provider.ProviderWithActions = &MerakiProvider{}

// MerakiProvider defines the provider implementation.
type MerakiProvider struct {
	// version is set to the provider version on release, "dev" when the
	// provider is built and ran locally, and "test" when running acceptance
	// testing.
	version string
}

// MerakiProviderModel describes the provider data model.
type MerakiProviderModel struct {
	ApiKey                        types.String `tfsdk:"api_key"`
	BaseUrl                       types.String `tfsdk:"base_url"`
	ReqTimeout                    types.String `tfsdk:"req_timeout"`
	Retries                       types.Int64  `tfsdk:"retries"`
	RequestsPerSecond             types.Int64  `tfsdk:"requests_per_second"`
	RetryOnErrorCodes             types.Set    `tfsdk:"retry_on_error_codes"`
	RestoreOriginalStateOnDestroy types.Bool   `tfsdk:"restore_original_state_on_destroy"`
	DeviceNotReadyRetryTimeout    types.String `tfsdk:"device_not_ready_retry_timeout"`
}

// MerakiProviderData describes the data maintained by the provider.
type MerakiProviderData struct {
	Client                        *meraki.Client
	RestoreOriginalStateOnDestroy bool
	// How long device-scoped resources retry the create request while the device isn't ready (0: no retry).
	DeviceNotReadyRetryTimeout time.Duration
}

// Metadata returns the provider type name.
func (p *MerakiProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "meraki"
	resp.Version = p.version
}

func (p *MerakiProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				MarkdownDescription: "Meraki Dashboard API key. This can also be set as the MERAKI_API_KEY environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
			"base_url": schema.StringAttribute{
				MarkdownDescription: "Base URL to be used. The default value is `https://api.meraki.com/api/v1`. This can also be set as the MERAKI_BASE_URL environment variable.",
				Optional:            true,
			},
			"req_timeout": schema.StringAttribute{
				MarkdownDescription: "Timeout for a single HTTPS request made to REST API before it is retried. This can also be set as the MERAKI_REQ_TIMEOUT environment variable. A string like `\"1s\"` means one second. Defaults to `\"5s\"`.",
				Optional:            true,
			},
			"retries": schema.Int64Attribute{
				MarkdownDescription: "Number of retries for REST API calls. This can also be set as the MERAKI_RETRIES environment variable. Defaults to `3`.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(0, 9),
				},
			},
			"requests_per_second": schema.Int64Attribute{
				MarkdownDescription: "Number of requests per second. This can also be set as the MERAKI_REQUESTS_PER_SECOND environment variable. Defaults to `10`.",
				Optional:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 100),
				},
			},
			"retry_on_error_codes": schema.SetAttribute{
				MarkdownDescription: "A list of HTTP error codes to retry on. This can also be set as the MERAKI_RETRY_ON_ERROR_CODES environment variable using a comma separated list.",
				ElementType:         types.Int64Type,
				Optional:            true,
			},
			"restore_original_state_on_destroy": schema.BoolAttribute{
				MarkdownDescription: "**Experimental.** Whether to restore the original state of singleton resources on destroy. If enabled, the provider will capture the initial state of singleton resources during creation and restore it when the resource is destroyed. This feature is experimental and may change in future releases. This can also be set as the MERAKI_RESTORE_ORIGINAL_STATE_ON_DESTROY environment variable. Defaults to `false`.",
				Optional:            true,
			},
			"device_not_ready_retry_timeout": schema.StringAttribute{
				MarkdownDescription: "How long to retry the create request of a device-scoped resource (`/devices/{serial}/...`, for example `meraki_device` or `meraki_switch_port`) while a device that was just claimed into a network isn't ready: the Dashboard API can return 404, 400 \"Device does not belong to a network\", or redirect (308, or 401 when the redirect is followed) for several minutes. Retries use the same exponential backoff as other retries. A string like `\"10m\"` means ten minutes; `\"0s\"` disables it. This can also be set as the MERAKI_DEVICE_NOT_READY_RETRY_TIMEOUT environment variable. Defaults to `\"10m\"`.",
				Optional:            true,
			},
		},
	}
}

func (p *MerakiProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// Retrieve provider data from configuration
	var config MerakiProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// User must provide an API key to the provider
	var apiKey string
	if config.ApiKey.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as API key",
		)
		return
	}

	if config.ApiKey.IsNull() {
		apiKey = os.Getenv("MERAKI_API_KEY")
	} else {
		apiKey = config.ApiKey.ValueString()
	}

	if apiKey == "" {
		// Error vs warning - empty value must stop execution
		resp.Diagnostics.AddError(
			"Unable to find API key",
			"API key cannot be an empty string",
		)
		return
	}

	// User can provide a Base URL to the provider
	var baseUrl string
	if config.BaseUrl.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as base url",
		)
		return
	}

	if config.BaseUrl.IsNull() {
		baseUrl = os.Getenv("MERAKI_BASE_URL")
		if baseUrl == "" {
			baseUrl = "https://api.meraki.com/api/v1"
		}
	} else {
		baseUrl = config.BaseUrl.ValueString()
	}

	var reqTimeout time.Duration
	if config.ReqTimeout.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as req_timeout",
		)
		return
	}

	var reqTimeoutStr string
	if config.ReqTimeout.IsNull() {
		reqTimeoutStr = os.Getenv("MERAKI_REQ_TIMEOUT")
		if reqTimeoutStr == "" {
			reqTimeoutStr = "5s"
		}
	} else {
		reqTimeoutStr = config.ReqTimeout.ValueString()
	}
	reqTimeout, err := time.ParseDuration(reqTimeoutStr)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to create client",
			fmt.Sprintf("Cannot parse the req_timeout string: %v", err),
		)
		return
	}

	var retries int64
	if config.Retries.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as retries",
		)
		return
	}

	if config.Retries.IsNull() {
		retriesStr := os.Getenv("MERAKI_RETRIES")
		if retriesStr == "" {
			retries = 3
		} else {
			retries, _ = strconv.ParseInt(retriesStr, 0, 64)
		}
	} else {
		retries = config.Retries.ValueInt64()
	}

	var requestsPerSecond int64
	if config.RequestsPerSecond.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as requests_per_second",
		)
		return
	}

	if config.RequestsPerSecond.IsNull() {
		requestsPerSecondStr := os.Getenv("MERAKI_REQUESTS_PER_SECOND")
		if requestsPerSecondStr == "" {
			requestsPerSecond = 10
		} else {
			requestsPerSecond, _ = strconv.ParseInt(requestsPerSecondStr, 0, 64)
		}
	} else {
		requestsPerSecond = config.RequestsPerSecond.ValueInt64()
	}

	var retryOnErrorCodes []int
	if config.RetryOnErrorCodes.IsUnknown() {
		// Cannot connect to client with an unknown value
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as retry_on_error_codes",
		)
		return
	}

	if config.RetryOnErrorCodes.IsNull() {
		retryOnErrorCodesStr := os.Getenv("MERAKI_RETRY_ON_ERROR_CODES")
		if retryOnErrorCodesStr == "" {
			retryOnErrorCodes = []int{}
		} else {
			codesStr := strings.Split(retryOnErrorCodesStr, ",")
			retryOnErrorCodes = make([]int, len(codesStr))
			for i := range retryOnErrorCodes {
				retryOnErrorCodes[i], _ = strconv.Atoi(codesStr[i])
			}
		}
	} else {
		config.RetryOnErrorCodes.ElementsAs(ctx, &retryOnErrorCodes, false)
	}

	var restoreOriginalStateOnDestroy bool
	if config.RestoreOriginalStateOnDestroy.IsUnknown() {
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as restore_original_state_on_destroy",
		)
		return
	}

	if config.RestoreOriginalStateOnDestroy.IsNull() {
		restoreOriginalStateOnDestroyStr := os.Getenv("MERAKI_RESTORE_ORIGINAL_STATE_ON_DESTROY")
		restoreOriginalStateOnDestroy = restoreOriginalStateOnDestroyStr == "true" || restoreOriginalStateOnDestroyStr == "True"
	} else {
		restoreOriginalStateOnDestroy = config.RestoreOriginalStateOnDestroy.ValueBool()
	}

	if config.DeviceNotReadyRetryTimeout.IsUnknown() {
		resp.Diagnostics.AddWarning(
			"Unable to create client",
			"Cannot use unknown value as device_not_ready_retry_timeout",
		)
		return
	}

	deviceNotReadyRetryTimeoutStr := config.DeviceNotReadyRetryTimeout.ValueString()
	if config.DeviceNotReadyRetryTimeout.IsNull() {
		deviceNotReadyRetryTimeoutStr = os.Getenv("MERAKI_DEVICE_NOT_READY_RETRY_TIMEOUT")
		if deviceNotReadyRetryTimeoutStr == "" {
			deviceNotReadyRetryTimeoutStr = "10m"
		}
	}
	deviceNotReadyRetryTimeout, err := time.ParseDuration(deviceNotReadyRetryTimeoutStr)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to create client",
			fmt.Sprintf("Cannot parse the device_not_ready_retry_timeout string: %v", err),
		)
		return
	}

	tflog.Debug(ctx, fmt.Sprint("Creating a new Meraki client",
		"  base_url=", baseUrl,
		"  req_timeout=", reqTimeout,
		"  retries=", retries,
		"  requests_per_second=", requestsPerSecond,
		"  retry_on_error_codes=", retryOnErrorCodes,
		"  device_not_ready_retry_timeout=", deviceNotReadyRetryTimeout,
	))

	// Create a new Meraki client and set it to the provider client
	c, err := meraki.NewClient(
		apiKey,
		meraki.BaseUrl(baseUrl),
		meraki.MaxRetries(int(retries)),
		meraki.RequestTimeout(reqTimeout),
		meraki.RetryOnErrorCodes(retryOnErrorCodes),
		meraki.RequestsPerSecond(int(requestsPerSecond)),
	)
	if err != nil {
		resp.Diagnostics.AddError(
			"Unable to create client",
			"Unable to create meraki client:\n\n"+err.Error(),
		)
		return
	}

	c.UserAgent = fmt.Sprintf("MerakiTerraform/%s Cisco", p.version)
	data := MerakiProviderData{
		Client:                        &c,
		RestoreOriginalStateOnDestroy: restoreOriginalStateOnDestroy,
		DeviceNotReadyRetryTimeout:    deviceNotReadyRetryTimeout,
	}
	resp.DataSourceData = &data
	resp.ResourceData = &data
	resp.ActionData = &data
}

func (p *MerakiProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewApplianceCellularFirewallRulesResource,
		NewApplianceConnectivityMonitoringDestinationsResource,
		NewApplianceContentFilteringResource,
		NewApplianceDNSLocalProfileResource,
		NewApplianceDNSLocalProfileAssignmentsResource,
		NewApplianceDNSLocalRecordResource,
		NewApplianceDNSSplitProfileResource,
		NewApplianceDNSSplitProfileAssignmentsResource,
		NewApplianceFirewallMulticastForwardingResource,
		NewApplianceFirewallSettingsResource,
		NewApplianceFirewalledServiceResource,
		NewApplianceInboundCellularFirewallRulesResource,
		NewApplianceInboundFirewallRulesResource,
		NewApplianceL3FirewallRulesResource,
		NewApplianceL7FirewallRulesResource,
		NewApplianceNetworkSecurityIntrusionResource,
		NewApplianceOneToManyNATRulesResource,
		NewApplianceOneToOneNATRulesResource,
		NewApplianceOrganizationSecurityIntrusionResource,
		NewAppliancePortResource,
		NewAppliancePortsResource,
		NewAppliancePortForwardingRulesResource,
		NewAppliancePrefixDelegatedStaticResource,
		NewAppliancePrefixDelegatedStaticsResource,
		NewApplianceRadioSettingsResource,
		NewApplianceRFProfileResource,
		NewApplianceRFProfilesResource,
		NewApplianceRoutingVRFsSettingsResource,
		NewApplianceSDWANInternetPoliciesResource,
		NewApplianceSecurityMalwareResource,
		NewApplianceSettingsResource,
		NewApplianceSingleLANResource,
		NewApplianceSiteToSiteVPNResource,
		NewApplianceSSIDResource,
		NewApplianceSSIDsResource,
		NewApplianceStaticRouteResource,
		NewApplianceThirdPartyVPNPeersResource,
		NewApplianceTrafficShapingResource,
		NewApplianceTrafficShapingCustomPerformanceClassResource,
		NewApplianceTrafficShapingCustomPerformanceClassesResource,
		NewApplianceTrafficShapingRulesResource,
		NewApplianceTrafficShapingUplinkBandwidthResource,
		NewApplianceTrafficShapingUplinkSelectionResource,
		NewApplianceTrafficShapingVPNExclusionsResource,
		NewApplianceUmbrellaAccountResource,
		NewApplianceUplinksSettingsResource,
		NewApplianceVLANResource,
		NewApplianceVLANsResource,
		NewApplianceVLANDHCPResource,
		NewApplianceVLANsSettingsResource,
		NewApplianceVMXAuthenticationTokenResource,
		NewApplianceVPNBGPResource,
		NewApplianceVPNFirewallRulesResource,
		NewApplianceVPNSiteToSiteHubVRFsResource,
		NewApplianceVPNSiteToSiteIPsecPeersSLAsResource,
		NewApplianceWarmSpareResource,
		NewCameraCustomAnalyticsResource,
		NewCameraDeviceWirelessProfilesResource,
		NewCameraQualityRetentionResource,
		NewCameraQualityRetentionProfileResource,
		NewCameraRoleResource,
		NewCameraSenseResource,
		NewCameraVideoSettingsResource,
		NewCameraWirelessProfileResource,
		NewCellularGatewayConnectivityMonitoringDestinationsResource,
		NewCellularGatewayDHCPResource,
		NewCellularGatewayLANResource,
		NewCellularGatewayPortForwardingRulesResource,
		NewCellularGatewaySubnetPoolResource,
		NewCellularGatewayUplinkResource,
		NewDeviceResource,
		NewDevicesResource,
		NewDeviceCellularSIMsResource,
		NewDeviceManagementInterfaceResource,
		NewInsightMonitoredMediaServerResource,
		NewNetworkResource,
		NewNetworkAlertsSettingsResource,
		NewNetworkClientPolicyResource,
		NewNetworkClientSplashAuthorizationStatusResource,
		NewNetworkDeviceClaimResource,
		NewNetworkDeviceClaimVMXResource,
		NewNetworkFirmwareUpgradesResource,
		NewNetworkFirmwareUpgradesRollbackResource,
		NewNetworkFloorPlanResource,
		NewNetworkGroupPolicyResource,
		NewNetworkGroupPoliciesResource,
		NewNetworkMerakiAuthUserResource,
		NewNetworkMerakiAuthUsersResource,
		NewNetworkMQTTBrokerResource,
		NewNetworkNetflowResource,
		NewNetworkSettingsResource,
		NewNetworkSNMPResource,
		NewNetworkSyslogServersResource,
		NewNetworkTrafficAnalysisResource,
		NewNetworkVLANProfileResource,
		NewNetworkVLANProfileAssignmentResource,
		NewNetworkWebhookHTTPServerResource,
		NewNetworkWebhookPayloadTemplateResource,
		NewNetworkWebhookPayloadTemplatesResource,
		NewNetworkWirelessRadioRRMResource,
		NewOrganizationResource,
		NewOrganizationAdaptivePolicyResource,
		NewOrganizationAdaptivePoliciesResource,
		NewOrganizationAdaptivePolicyACLResource,
		NewOrganizationAdaptivePolicyGroupResource,
		NewOrganizationAdaptivePolicyGroupsResource,
		NewOrganizationAdaptivePolicySettingsResource,
		NewOrganizationAdminResource,
		NewOrganizationAlertsProfileResource,
		NewOrganizationAuthRADIUSServerResource,
		NewOrganizationBrandingPoliciesPrioritiesResource,
		NewOrganizationBrandingPolicyResource,
		NewOrganizationConfigTemplateResource,
		NewOrganizationEarlyAccessFeaturesOptInResource,
		NewOrganizationExtensionsThousandEyesNetworkResource,
		NewOrganizationIntegrationsXDRNetworksResource,
		NewOrganizationInventoryClaimResource,
		NewOrganizationLicenseResource,
		NewOrganizationLicensesResource,
		NewOrganizationLoginSecurityResource,
		NewOrganizationPolicyObjectResource,
		NewOrganizationPolicyObjectsResource,
		NewOrganizationPolicyObjectGroupResource,
		NewOrganizationPolicyObjectGroupsResource,
		NewOrganizationSAMLResource,
		NewOrganizationSAMLIdPResource,
		NewOrganizationSAMLIdPsResource,
		NewOrganizationSAMLRoleResource,
		NewOrganizationSNMPResource,
		NewRoutingVRFResource,
		NewSensorAlertsProfileResource,
		NewSensorAlertsProfilesResource,
		NewSensorMQTTBrokerResource,
		NewSensorMQTTBrokersResource,
		NewSensorRelationshipsResource,
		NewSMAdminRoleResource,
		NewSMAdminRolesResource,
		NewSMTargetGroupResource,
		NewSwitchAccessControlListsResource,
		NewSwitchAccessPolicyResource,
		NewSwitchAccessPoliciesResource,
		NewSwitchAlternateManagementInterfaceResource,
		NewSwitchDHCPServerPolicyResource,
		NewSwitchDHCPServerPolicyARPInspectionTrustedServerResource,
		NewSwitchDSCPToCoSMappingsResource,
		NewSwitchLinkAggregationResource,
		NewSwitchLinkAggregationsResource,
		NewSwitchMTUResource,
		NewSwitchOrganizationPortsProfileResource,
		NewSwitchOrganizationPortsProfilesAutomationResource,
		NewSwitchPortResource,
		NewSwitchPortsResource,
		NewSwitchPortScheduleResource,
		NewSwitchQoSRuleResource,
		NewSwitchQoSRuleOrderResource,
		NewSwitchRoutingInterfaceResource,
		NewSwitchRoutingInterfacesResource,
		NewSwitchRoutingInterfaceDHCPResource,
		NewSwitchRoutingMulticastResource,
		NewSwitchRoutingMulticastRendezvousPointResource,
		NewSwitchRoutingMulticastRendezvousPointsResource,
		NewSwitchRoutingOSPFResource,
		NewSwitchRoutingStaticRouteResource,
		NewSwitchRoutingStaticRoutesResource,
		NewSwitchSettingsResource,
		NewSwitchStackResource,
		NewSwitchStackRoutingInterfaceResource,
		NewSwitchStackRoutingInterfacesResource,
		NewSwitchStackRoutingInterfaceDHCPResource,
		NewSwitchStackRoutingStaticRouteResource,
		NewSwitchStackRoutingStaticRoutesResource,
		NewSwitchStormControlResource,
		NewSwitchSTPResource,
		NewSwitchWarmSpareResource,
		NewWirelessAirMarshalRuleResource,
		NewWirelessAirMarshalSettingsResource,
		NewWirelessAlternateManagementInterfaceResource,
		NewWirelessBillingResource,
		NewWirelessDeviceBluetoothSettingsResource,
		NewWirelessDeviceElectronicShelfLabelResource,
		NewWirelessDevicesProvisioningDeploymentResource,
		NewWirelessDevicesProvisioningDeploymentsResource,
		NewWirelessEthernetPortProfileResource,
		NewWirelessEthernetPortProfileAssignResource,
		NewWirelessEthernetPortProfileDefaultResource,
		NewWirelessLocationScanningResource,
		NewWirelessLocationScanningReceiverResource,
		NewWirelessMQTTSettingsResource,
		NewWirelessNetworkBluetoothSettingsResource,
		NewWirelessNetworkElectronicShelfLabelResource,
		NewWirelessRadioSettingsResource,
		NewWirelessRFProfileResource,
		NewWirelessRFProfilesResource,
		NewWirelessSettingsResource,
		NewWirelessSSIDResource,
		NewWirelessSSIDsResource,
		NewWirelessSSIDBonjourForwardingResource,
		NewWirelessSSIDDeviceTypeGroupPoliciesResource,
		NewWirelessSSIDEAPOverrideResource,
		NewWirelessSSIDFirewallIsolationAllowlistEntryResource,
		NewWirelessSSIDHotspot20Resource,
		NewWirelessSSIDIdentityPSKResource,
		NewWirelessSSIDIdentityPSKsResource,
		NewWirelessSSIDL3FirewallRulesResource,
		NewWirelessSSIDL7FirewallRulesResource,
		NewWirelessSSIDOpenRoamingResource,
		NewWirelessSSIDSchedulesResource,
		NewWirelessSSIDSplashSettingsResource,
		NewWirelessSSIDTrafficShapingRulesResource,
		NewWirelessSSIDVPNResource,
		NewWirelessZigbeeResource,
		NewWirelessZigbeeDeviceResource,
		NewWirelessZigbeeDoorLockResource,
	}
}

func (p *MerakiProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewApplianceCellularFirewallRulesDataSource,
		NewApplianceConnectivityMonitoringDestinationsDataSource,
		NewApplianceContentFilteringDataSource,
		NewApplianceDNSLocalProfileDataSource,
		NewApplianceDNSLocalProfilesDataSource,
		NewApplianceDNSLocalRecordDataSource,
		NewApplianceDNSLocalRecordsDataSource,
		NewApplianceDNSSplitProfileDataSource,
		NewApplianceDNSSplitProfilesDataSource,
		NewApplianceFirewallMulticastForwardingDataSource,
		NewApplianceFirewallSettingsDataSource,
		NewApplianceFirewalledServiceDataSource,
		NewApplianceInboundCellularFirewallRulesDataSource,
		NewApplianceInboundFirewallRulesDataSource,
		NewApplianceL3FirewallRulesDataSource,
		NewApplianceL7FirewallRulesDataSource,
		NewApplianceNetworkSecurityIntrusionDataSource,
		NewApplianceOneToManyNATRulesDataSource,
		NewApplianceOneToOneNATRulesDataSource,
		NewApplianceOrganizationSecurityIntrusionDataSource,
		NewAppliancePortDataSource,
		NewAppliancePortForwardingRulesDataSource,
		NewAppliancePortsDataSource,
		NewAppliancePrefixDelegatedStaticDataSource,
		NewAppliancePrefixDelegatedStaticsDataSource,
		NewApplianceRadioSettingsDataSource,
		NewApplianceRFProfileDataSource,
		NewApplianceRFProfilesDataSource,
		NewApplianceRoutingVRFsSettingsDataSource,
		NewApplianceSecurityMalwareDataSource,
		NewApplianceSettingsDataSource,
		NewApplianceSingleLANDataSource,
		NewApplianceSiteToSiteVPNDataSource,
		NewApplianceSSIDDataSource,
		NewApplianceSSIDsDataSource,
		NewApplianceStaticRouteDataSource,
		NewApplianceStaticRoutesDataSource,
		NewApplianceThirdPartyVPNPeersDataSource,
		NewApplianceTrafficShapingDataSource,
		NewApplianceTrafficShapingCustomPerformanceClassDataSource,
		NewApplianceTrafficShapingCustomPerformanceClassesDataSource,
		NewApplianceTrafficShapingRulesDataSource,
		NewApplianceTrafficShapingUplinkBandwidthDataSource,
		NewApplianceTrafficShapingUplinkSelectionDataSource,
		NewApplianceTrafficShapingVPNExclusionsDataSource,
		NewApplianceUplinksSettingsDataSource,
		NewApplianceVLANDataSource,
		NewApplianceVLANsDataSource,
		NewApplianceVLANsSettingsDataSource,
		NewApplianceVPNBGPDataSource,
		NewApplianceVPNFirewallRulesDataSource,
		NewApplianceVPNSiteToSiteHubVRFsDataSource,
		NewApplianceVPNSiteToSiteIPsecPeersSLAsDataSource,
		NewApplianceWarmSpareDataSource,
		NewCameraCustomAnalyticsDataSource,
		NewCameraDeviceWirelessProfilesDataSource,
		NewCameraQualityRetentionDataSource,
		NewCameraQualityRetentionProfileDataSource,
		NewCameraQualityRetentionProfilesDataSource,
		NewCameraRoleDataSource,
		NewCameraRolesDataSource,
		NewCameraSenseDataSource,
		NewCameraVideoSettingsDataSource,
		NewCameraWirelessProfileDataSource,
		NewCameraWirelessProfilesDataSource,
		NewCellularGatewayConnectivityMonitoringDestinationsDataSource,
		NewCellularGatewayDHCPDataSource,
		NewCellularGatewayLANDataSource,
		NewCellularGatewayPortForwardingRulesDataSource,
		NewCellularGatewaySubnetPoolDataSource,
		NewCellularGatewayUplinkDataSource,
		NewDeviceDataSource,
		NewDeviceCellularSIMsDataSource,
		NewDeviceManagementInterfaceDataSource,
		NewInsightMonitoredMediaServerDataSource,
		NewNetworkDataSource,
		NewNetworksDataSource,
		NewNetworkAlertsSettingsDataSource,
		NewNetworkClientPolicyDataSource,
		NewNetworkClientSplashAuthorizationStatusDataSource,
		NewNetworkDevicesDataSource,
		NewNetworkFirmwareUpgradesDataSource,
		NewNetworkFloorPlanDataSource,
		NewNetworkFloorPlansDataSource,
		NewNetworkGroupPolicyDataSource,
		NewNetworkGroupPoliciesDataSource,
		NewNetworkMerakiAuthUserDataSource,
		NewNetworkMerakiAuthUsersDataSource,
		NewNetworkMQTTBrokerDataSource,
		NewNetworkMQTTBrokersDataSource,
		NewNetworkNetflowDataSource,
		NewNetworkPoliciesByClientDataSource,
		NewNetworkSettingsDataSource,
		NewNetworkSNMPDataSource,
		NewNetworkSyslogServersDataSource,
		NewNetworkTrafficAnalysisDataSource,
		NewNetworkVLANProfileDataSource,
		NewNetworkVLANProfilesDataSource,
		NewNetworkVLANProfileAssignmentDataSource,
		NewNetworkVLANProfileAssignmentsByDeviceDataSource,
		NewNetworkWebhookHTTPServerDataSource,
		NewNetworkWebhookHTTPServersDataSource,
		NewNetworkWebhookPayloadTemplateDataSource,
		NewNetworkWebhookPayloadTemplatesDataSource,
		NewNetworkWirelessRadioRRMDataSource,
		NewOrganizationDataSource,
		NewOrganizationsDataSource,
		NewOrganizationAdaptivePolicyDataSource,
		NewOrganizationAdaptivePoliciesDataSource,
		NewOrganizationAdaptivePolicyACLDataSource,
		NewOrganizationAdaptivePolicyACLsDataSource,
		NewOrganizationAdaptivePolicyGroupDataSource,
		NewOrganizationAdaptivePolicyGroupsDataSource,
		NewOrganizationAdaptivePolicySettingsDataSource,
		NewOrganizationAdminDataSource,
		NewOrganizationAdminsDataSource,
		NewOrganizationAlertsProfileDataSource,
		NewOrganizationAlertsProfilesDataSource,
		NewOrganizationAuthRADIUSServerDataSource,
		NewOrganizationAuthRADIUSServersDataSource,
		NewOrganizationBrandingPoliciesPrioritiesDataSource,
		NewOrganizationBrandingPolicyDataSource,
		NewOrganizationBrandingPoliciesDataSource,
		NewOrganizationConfigTemplateDataSource,
		NewOrganizationConfigTemplatesDataSource,
		NewOrganizationDevicesDataSource,
		NewOrganizationEarlyAccessFeaturesDataSource,
		NewOrganizationEarlyAccessFeaturesOptInDataSource,
		NewOrganizationEarlyAccessFeaturesOptInsDataSource,
		NewOrganizationExtensionsThousandEyesNetworkDataSource,
		NewOrganizationExtensionsThousandEyesNetworksDataSource,
		NewOrganizationFirmwareUpgradesDataSource,
		NewOrganizationIntegrationsXDRNetworksDataSource,
		NewOrganizationInventoryDevicesDataSource,
		NewOrganizationLicenseDataSource,
		NewOrganizationLicensesDataSource,
		NewOrganizationLoginSecurityDataSource,
		NewOrganizationPolicyObjectDataSource,
		NewOrganizationPolicyObjectsDataSource,
		NewOrganizationPolicyObjectGroupDataSource,
		NewOrganizationPolicyObjectGroupsDataSource,
		NewOrganizationSAMLDataSource,
		NewOrganizationSAMLIdPDataSource,
		NewOrganizationSAMLIdPsDataSource,
		NewOrganizationSAMLRoleDataSource,
		NewOrganizationSAMLRolesDataSource,
		NewOrganizationSNMPDataSource,
		NewRoutingVRFDataSource,
		NewRoutingVRFsDataSource,
		NewSensorAlertsProfileDataSource,
		NewSensorAlertsProfilesDataSource,
		NewSensorMQTTBrokerDataSource,
		NewSensorMQTTBrokersDataSource,
		NewSensorNetworkRelationshipsDataSource,
		NewSensorRelationshipsDataSource,
		NewSMAdminRoleDataSource,
		NewSMAdminRolesDataSource,
		NewSMTargetGroupDataSource,
		NewSMTargetGroupsDataSource,
		NewSwitchAccessControlListsDataSource,
		NewSwitchAccessPolicyDataSource,
		NewSwitchAccessPoliciesDataSource,
		NewSwitchAlternateManagementInterfaceDataSource,
		NewSwitchDHCPServerPolicyDataSource,
		NewSwitchDHCPServerPolicyARPInspectionTrustedServerDataSource,
		NewSwitchDHCPServerPolicyARPInspectionTrustedServersDataSource,
		NewSwitchDSCPToCoSMappingsDataSource,
		NewSwitchLinkAggregationDataSource,
		NewSwitchLinkAggregationsDataSource,
		NewSwitchMTUDataSource,
		NewSwitchOrganizationPortsProfileDataSource,
		NewSwitchOrganizationPortsProfilesDataSource,
		NewSwitchOrganizationPortsProfilesAutomationDataSource,
		NewSwitchOrganizationPortsProfilesAutomationsDataSource,
		NewSwitchPortDataSource,
		NewSwitchPortScheduleDataSource,
		NewSwitchPortSchedulesDataSource,
		NewSwitchPortsDataSource,
		NewSwitchQoSRuleDataSource,
		NewSwitchQoSRulesDataSource,
		NewSwitchQoSRuleOrderDataSource,
		NewSwitchRoutingInterfaceDataSource,
		NewSwitchRoutingInterfacesDataSource,
		NewSwitchRoutingInterfaceDHCPDataSource,
		NewSwitchRoutingMulticastDataSource,
		NewSwitchRoutingMulticastRendezvousPointDataSource,
		NewSwitchRoutingMulticastRendezvousPointsDataSource,
		NewSwitchRoutingOSPFDataSource,
		NewSwitchRoutingStaticRouteDataSource,
		NewSwitchRoutingStaticRoutesDataSource,
		NewSwitchSettingsDataSource,
		NewSwitchStackDataSource,
		NewSwitchStacksDataSource,
		NewSwitchStackRoutingInterfaceDataSource,
		NewSwitchStackRoutingInterfacesDataSource,
		NewSwitchStackRoutingInterfaceDHCPDataSource,
		NewSwitchStackRoutingStaticRouteDataSource,
		NewSwitchStackRoutingStaticRoutesDataSource,
		NewSwitchStormControlDataSource,
		NewSwitchSTPDataSource,
		NewSwitchWarmSpareDataSource,
		NewWirelessAirMarshalRuleDataSource,
		NewWirelessAirMarshalSettingsDataSource,
		NewWirelessAlternateManagementInterfaceDataSource,
		NewWirelessBillingDataSource,
		NewWirelessDeviceBluetoothSettingsDataSource,
		NewWirelessDeviceElectronicShelfLabelDataSource,
		NewWirelessDevicesProvisioningDeploymentDataSource,
		NewWirelessDevicesProvisioningDeploymentsDataSource,
		NewWirelessEthernetPortProfileDataSource,
		NewWirelessEthernetPortProfilesDataSource,
		NewWirelessEthernetPortProfileDefaultDataSource,
		NewWirelessLocationScanningDataSource,
		NewWirelessLocationScanningReceiverDataSource,
		NewWirelessLocationScanningReceiversDataSource,
		NewWirelessMQTTSettingsDataSource,
		NewWirelessNetworkBluetoothSettingsDataSource,
		NewWirelessNetworkElectronicShelfLabelDataSource,
		NewWirelessRadioSettingsDataSource,
		NewWirelessRFProfileDataSource,
		NewWirelessRFProfilesDataSource,
		NewWirelessSettingsDataSource,
		NewWirelessSSIDDataSource,
		NewWirelessSSIDBonjourForwardingDataSource,
		NewWirelessSSIDDeviceTypeGroupPoliciesDataSource,
		NewWirelessSSIDEAPOverrideDataSource,
		NewWirelessSSIDFirewallIsolationAllowlistEntryDataSource,
		NewWirelessSSIDFirewallIsolationAllowlistEntriesDataSource,
		NewWirelessSSIDHotspot20DataSource,
		NewWirelessSSIDIdentityPSKDataSource,
		NewWirelessSSIDIdentityPSKsDataSource,
		NewWirelessSSIDL3FirewallRulesDataSource,
		NewWirelessSSIDL7FirewallRulesDataSource,
		NewWirelessSSIDOpenRoamingDataSource,
		NewWirelessSSIDSchedulesDataSource,
		NewWirelessSSIDSplashSettingsDataSource,
		NewWirelessSSIDTrafficShapingRulesDataSource,
		NewWirelessSSIDVPNDataSource,
		NewWirelessSSIDsDataSource,
		NewWirelessZigbeeDataSource,
		NewWirelessZigbeeDeviceDataSource,
		NewWirelessZigbeeDoorLockDataSource,
	}
}

func (p *MerakiProvider) Actions(ctx context.Context) []func() action.Action {
	return []func() action.Action{
		NewBlinkDeviceLedsAction,
		NewGenerateApplianceVMXAuthenticationTokenAction,
		NewRebootDeviceAction,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &MerakiProvider{
			version: version,
		}
	}
}

// End of section. //template:end provider
