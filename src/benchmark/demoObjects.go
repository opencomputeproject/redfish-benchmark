package main

import (
	"Redfish/AccountService/AccountProviderTypes"
	"Redfish/AccountService/AccountService"
	"Redfish/AccountService/Authentication"
	"Redfish/AccountService/AuthenticationTypes"
	"Redfish/AccountService/ExternalAccountProvider"
	"Redfish/AccountService/LDAPSearchSettings"
	"Redfish/AccountService/LDAPService"
	"Redfish/AccountService/LocalAccountAuth"
	"Redfish/AccountService/MultiFactorAuth"
	"Redfish/AccountService/OAuth2Mode"
	"Redfish/AccountService/OAuth2Service"
	"Redfish/AccountService/OneTimePasscode"
	"Redfish/AccountService/RoleMapping"
	"Redfish/ComputerSystem/Boot"
	"Redfish/ComputerSystem/BootProgress"
	"Redfish/ComputerSystem/BootProgressTypes"
	"Redfish/ComputerSystem/BootSource"
	"Redfish/ComputerSystem/BootSourceOverrideEnabled"
	"Redfish/ComputerSystem/BootSourceOverrideMode"
	"Redfish/ComputerSystem/ComputerSystem"
	"Redfish/ComputerSystem/HostingRole"
	"Redfish/ComputerSystem/IndicatorLED"
	"Redfish/ComputerSystem/InterfaceType"
	"Redfish/ComputerSystem/MemoryMirroring"
	"Redfish/ComputerSystem/MemorySummary"
	"Redfish/ComputerSystem/ProcessorSummary"
	"Redfish/ComputerSystem/SystemType"
	"Redfish/ComputerSystem/TrustedModules"
	"Redfish/Manager/CommandConnectTypesSupported"
	"Redfish/Manager/CommandShell"
	"Redfish/Manager/DateTimeSource"
	"Redfish/Manager/GraphicalConnectTypesSupported"
	"Redfish/Manager/GraphicalConsole"
	"Redfish/Manager/Manager"
	"Redfish/Manager/ManagerType"
	"Redfish/Manager/SerialConnectTypesSupported"
	"Redfish/Manager/SerialConsole"
	"Redfish/ManagerAccount/AccountTypes"
	"Redfish/Memory/BaseModuleType"
	"Redfish/Memory/ErrorCorrection"
	"Redfish/Memory/Memory"
	"Redfish/Memory/MemoryDeviceType"
	"Redfish/Memory/MemoryLocation"
	"Redfish/Memory/MemoryMedia"
	"Redfish/Memory/MemoryType"
	"Redfish/Resource"
	"Redfish/ServiceRoot/Expand"
	"Redfish/ServiceRoot/Links"
	"Redfish/ServiceRoot/ProtocolFeaturesSupported"
	"Redfish/ServiceRoot/ServiceRoot"
	"Redfish/SoftwareInventory/AdditionalVersions"
	"Redfish/odata"
	"time"

	"google.golang.org/protobuf/proto"
)

// Map of defined objects for protoreflection purposes
// These objects are transcriptions of the Redfish mockup 'public-rackmount1'
var demoObjectsProtobuf = map[string]proto.Message{
	"/redfish/v1":                                  &demoServiceRootProto,
	"/redfish/v1/AccountService":                   &demoAccountServiceProto,
	"/redfish/v1/Managers/BMC":                     &demoManagerProto,
	"/redfish/v1/Systems/437XR1138R2":              &demoSystemProto,
	"/redfish/v1/Systems/437XR1138R2/Memory/DIMM1": &demoMemoryProto,
}

// Demo Objects (go Structs)
var demoServiceRootObj demoServiceRootStruct
var demoAccountServiceObj demoAccountServiceStruct
var demoManagerObj demoManagerStruct
var demoSystemObj demoSystemStruct
var demoMemoryObj demoMemoryStruct

var demoServiceRootProto ServiceRoot.ServiceRoot = ServiceRoot.ServiceRoot{
	Odataid:            &odata.Id{Id: "/redfish/v1"},
	Odatatype:          &odata.Type{Type: "#ServiceRoot.v1_19_0.ServiceRoot"},
	AccountService:     &odata.Id{Id: "/redfish/v1/AccountService"},
	CertificateService: &odata.Id{Id: "/redfish/v1/CertificateService"},
	Chassis:            &odata.Id{Id: "/redfish/v1/Chassis"},
	ComponentIntegrity: &odata.Id{Id: "/redfish/v1/ComponentIntegrity"},
	EventService:       &odata.Id{Id: "/redfish/v1/EventService"},
	Id:                 &Resource.Id{Id: proto.String("RootService")},
	KeyService:         &odata.Id{Id: "/redfish/v1/KeyService"},
	Links: &Links.Links{
		Sessions: &odata.Id{Id: "/redfish/v1/SessionService/Sessions"},
	},
	Managers: &odata.Id{Id: "/redfish/v1/Managers/"},
	Name:     &Resource.Name{Name: proto.String("HPE RESTful Root Service")},
	// No OEM
	ProtocolFeaturesSupported: &ProtocolFeaturesSupported.ProtocolFeaturesSupported{
		ExcerptQuery: proto.Bool(true),
		ExpandQuery: &Expand.Expand{
			ExpandAll: proto.Bool(true),
			Levels:    proto.Bool(true),
			Links:     proto.Bool(true),
			MaxLevels: proto.Int32(6),
			NoLinks:   proto.Bool(true),
		},
		FilterQuery:     proto.Bool(true),
		OnlyMemberQuery: proto.Bool(true),
		SelectQuery:     proto.Bool(true),
	},
	RedfishVersion: proto.String("1.15.0"),
	Registries:     &odata.Id{Id: "/redfish/v1/Registries/"},
	SessionService: &odata.Id{Id: "/redfish/v1/SessionService/"},
	Systems:        &odata.Id{Id: "/redfish/v1/Systems/"},
	Tasks:          &odata.Id{Id: "/redfish/v1/TaskService/"},
	Uuid:           proto.String("92384634-2938-2342-8820-489239905423"),
	UpdateService:  &odata.Id{Id: "/redfish/v1/UpdateService/"},
}

var demoAccountServiceProto AccountService.AccountService = AccountService.AccountService{
	Odataid:                           &odata.Id{Id: "/redfish/v1/AccountService"},
	Odatatype:                         &odata.Type{Type: "#AccountService.v1_18.0.AccountService"},
	AccountLockoutCounterResetAfter:   proto.Int32(30),
	AccountLockoutCounterResetEnabled: proto.Bool(true),
	AccountLockoutDuration:            proto.Int32(30),
	AccountLockoutThreshold:           proto.Int32(5),
	Accounts:                          &odata.Id{Id: "/redfish/v1/AccountService/Accounts"},
	ActiveDirectory: &ExternalAccountProvider.ExternalAccountProvider{
		AccountProviderType: AccountProviderTypes.AccountProviderTypes_ACCOUNT_PROVIDER_TYPES_ACTIVE_DIRECTORY_SERVICE.Enum(),
		Authentication: &Authentication.Authentication{
			AuthenticationType: AuthenticationTypes.AuthenticationTypes_AUTHENTICATION_TYPES_KERBEROS_KEYTAB.Enum(),
			// KerberosKeytab:     "null", // TODO: MAKE NULLABLE
		},
		RemoteRoleMapping: []*RoleMapping.RoleMapping{
			{
				LocalAccountTypes: []AccountTypes.AccountTypes{
					AccountTypes.AccountTypes_ACCOUNT_TYPES_REDFISH,
					AccountTypes.AccountTypes_ACCOUNT_TYPES_HOST_CONSOLE,
					AccountTypes.AccountTypes_ACCOUNT_TYPES_MANAGER_CONSOLE,
				},
				LocalRole:   proto.String("Administrator"),
				RemoteGroup: proto.String("Administrators"),
			},
			{
				LocalAccountTypes: []AccountTypes.AccountTypes{
					AccountTypes.AccountTypes_ACCOUNT_TYPES_REDFISH,
					AccountTypes.AccountTypes_ACCOUNT_TYPES_HOST_CONSOLE,
				},
				LocalRole:  proto.String("Operator"),
				RemoteUser: proto.String("DOMAIN\\Bob"),
			},
			{
				LocalAccountTypes: []AccountTypes.AccountTypes{
					AccountTypes.AccountTypes_ACCOUNT_TYPES_REDFISH,
					AccountTypes.AccountTypes_ACCOUNT_TYPES_HOST_CONSOLE,
				},
				LocalRole:   proto.String("ReadOnly"),
				RemoteGroup: proto.String("Everybody"),
			},
		},
		ServiceAddresses: []string{
			"ad1.example.org",
			"ad2.example.org",
		},
		ServiceEnabled: proto.Bool(true),
	},
	AdditionalExternalAccountProviders: &odata.Id{Id: "/redfish/v1/AccountService/ExternalAccountProviders"},
	AuthFailureLoggingThreshold:        proto.Int32(3),
	Description:                        &Resource.Description{Description: proto.String("Account Service")},
	EnforcePasswordHistoryCount:        proto.Int32(10),
	Id:                                 &Resource.Id{Id: proto.String("AccountService")},
	Ldap: &ExternalAccountProvider.ExternalAccountProvider{
		AccountProviderType: AccountProviderTypes.AccountProviderTypes_ACCOUNT_PROVIDER_TYPES_LDAP_SERVICE.Enum(),
		Authentication: &Authentication.Authentication{
			AuthenticationType: AuthenticationTypes.AuthenticationTypes_AUTHENTICATION_TYPES_USERNAME_AND_PASSWORD.Enum(),
			Password:           proto.String("null"),
			Username:           proto.String("cn=Manager,dc=example,dc=org"),
		},
		LdapService: &LDAPService.LDAPService{
			SearchSettings: &LDAPSearchSettings.LDAPSearchSettings{
				BaseDistinguishedNames: []string{
					"dc=example,dc=org",
				},
				EmailAttribute:    proto.String("mail"),
				GroupsAttribute:   proto.String("memberof"),
				UsernameAttribute: proto.String("uid"),
			},
		},
		RemoteRoleMapping: []*RoleMapping.RoleMapping{
			{
				LocalAccountTypes: []AccountTypes.AccountTypes{
					AccountTypes.AccountTypes_ACCOUNT_TYPES_REDFISH,
					AccountTypes.AccountTypes_ACCOUNT_TYPES_HOST_CONSOLE,
					AccountTypes.AccountTypes_ACCOUNT_TYPES_MANAGER_CONSOLE,
				},
				LocalRole:  proto.String("Administrator"),
				RemoteUser: proto.String("cn=Manager,dc=example,dc=org"),
			},
			{
				LocalAccountTypes: []AccountTypes.AccountTypes{
					AccountTypes.AccountTypes_ACCOUNT_TYPES_REDFISH,
					AccountTypes.AccountTypes_ACCOUNT_TYPES_HOST_CONSOLE,
					AccountTypes.AccountTypes_ACCOUNT_TYPES_MANAGER_CONSOLE,
				},
				LocalRole:  proto.String("Administrator"),
				RemoteUser: proto.String("cn=Admins,ou=Groups,dc=example,dc=org"),
			},
			{
				LocalAccountTypes: []AccountTypes.AccountTypes{
					AccountTypes.AccountTypes_ACCOUNT_TYPES_REDFISH,
					AccountTypes.AccountTypes_ACCOUNT_TYPES_HOST_CONSOLE,
				},
				LocalRole:  proto.String("Operator"),
				RemoteUser: proto.String("cn=PowerUsers,ou=Groups,dc=example,dc=org"),
			},
			{
				LocalAccountTypes: []AccountTypes.AccountTypes{
					AccountTypes.AccountTypes_ACCOUNT_TYPES_REDFISH,
				},
				LocalRole:  proto.String("ReadOnly"),
				RemoteUser: proto.String("(cn=*)"),
			},
		},
		ServiceAddresses: []string{"ldaps://ldap.example.org:636"},
		ServiceEnabled:   proto.Bool(true),
	},
	LocalAccountAuth:  LocalAccountAuth.LocalAccountAuth_LOCAL_ACCOUNT_AUTH_ENABLED.Enum(),
	MinPasswordLength: proto.Int32(8),
	MultiFactorAuth: &MultiFactorAuth.MultiFactorAuth{
		OneTimePasscode: &OneTimePasscode.OneTimePasscode{
			Enabled: proto.Bool(true),
		},
	},
	Name: &Resource.Name{Name: proto.String("Account Service")},
	Oauth2: &ExternalAccountProvider.ExternalAccountProvider{
		AccountProviderType: AccountProviderTypes.AccountProviderTypes_ACCOUNT_PROVIDER_TYPES_OAUTH2.Enum(),
		Oauth2Service: &OAuth2Service.OAuth2Service{
			Audience: []string{
				"23:11:8A:33:CF:EA",
				"92384634-2938-2342-8820-489239905423",
			},
			Issuer:                  proto.String("https://contoso.org/services/oauth2"),
			Mode:                    OAuth2Mode.OAuth2Mode_OAUTH2_MODE_DISCOVERY.Enum(),
			OauthServiceSigningKeys: proto.String("ewogICAgImtleXMiOiBbCiAgICAgICAgewogICAgICAgICAgICAiZSI6ICJBUUFCIiwKICAgICAgICAgICAgImtpZCI6ICJvV1F2Tl8tRUxnd25HMzFNTEl4Rm5hTVlfNTd0Wk9FSUVQYnpaYlBqS2FBIiwKICAgICAgICAgICAgImt0eSI6ICJSU0EiLAogICAgICAgICAgICAibiI6ICJvYS1Kb2pkSGw2VHQ3N2Vma2h6aW5MMU9XNmZjMGhjQjloOTN2WUZyRVlPakozRjhfTFh1c1ItMW95MUFKdExZcF9KeVI4Q1ZET28yVGNCaTBuSkhKczF1dkN4WWljX202WE5vMHptVm1VQ2hVMnBYSlBGelZKRGV5VVhIWWVONG5yQ1k4XzlTLXlzWnlKa2RRaWJmeHlBRndUMHdpNlZldF9MYTE4N3JNZUFCU0tXdEdIVmpkOWk1UmhELWNGU1JaNk05M0s2bXFPUUpaX0pMXzJKUU93aGk5dFl4Q2drVVpqc1gyWXowMEZpdUVTWDhHcXRGQlI1UzhIT2p0b2FhZUJrTk5hYWZFOFdSUVl6QlVmOHpiNkVobUFMemc0Z0YxTVhRb3dZV25GcGpzYXcwNVRONHk3SWZJUVhLODlqbGxnbWFkWVVjbndaUmRMc1o2VTdBS1EiCiAgICAgICAgfQogICAgXQp9"),
		},
		ServiceAddresses: []string{"https://contoso.org/.well-known/oauth-authorization-server"},
		ServiceEnabled:   proto.Bool(true),
	},
	OutboundConnections:         &odata.Id{Id: "/redfish/v1/AccountService/OutboundConnections"},
	RequireChangePasswordAction: proto.Bool(false),
	Roles:                       &odata.Id{Id: "/redfish/v1/AccountService/Roles"},
	ServiceEnabled:              proto.Bool(true),
	Status: &Resource.Status{
		Health: Resource.Health_HEALTH_OK.Enum(),
		State:  Resource.State_STATE_ENABLED.Enum(),
	},
}

var demoManagerProto Manager.Manager = Manager.Manager{
	Odatatype:             &odata.Type{Type: "#Manager.v1_22_0.Manager"},
	Id:                    &Resource.Id{Id: proto.String("BMC")},
	Name:                  &Resource.Name{Name: proto.String("Manager")},
	ManagerType:           ManagerType.ManagerType_MANAGER_TYPE_B_M_C.Enum(),
	Description:           &Resource.Description{Description: proto.String("Contoso BMC")},
	ServiceEntryPointUuid: &Resource.UUID{Uuid: proto.String("92384634-2938-2342-8820-489239905423")},
	Uuid:                  &Resource.UUID{Uuid: proto.String("58893887-8974-2487-2389-841168418919")},
	Model:                 proto.String("Joo Janta 200"),
	DateTime:              proto.String("2015-03-13T04:14:33+06:00"),
	DateTimeLocalOffset:   proto.String("+06:00"),
	DateTimeSource:        DateTimeSource.DateTimeSource_DATE_TIME_SOURCE_N_T_P.Enum(),
	Status: &Resource.Status{
		State:  Resource.State_STATE_ENABLED.Enum(),
		Health: Resource.Health_HEALTH_OK.Enum(),
	},
	PowerState: Resource.PowerState_POWER_STATE_ON.Enum(),
	GraphicalConsole: &GraphicalConsole.GraphicalConsole{
		ServiceEnabled:        proto.Bool(true),
		MaxConcurrentSessions: proto.Int32(2),
		ConnectTypesSupported: []GraphicalConnectTypesSupported.GraphicalConnectTypesSupported{
			GraphicalConnectTypesSupported.GraphicalConnectTypesSupported_GRAPHICAL_CONNECT_TYPES_SUPPORTED_K_V_M_IP,
		},
	},
	SerialConsole: &SerialConsole.SerialConsole{
		ServiceEnabled:        proto.Bool(true),
		MaxConcurrentSessions: proto.Int32(1),
		ConnectTypesSupported: []SerialConnectTypesSupported.SerialConnectTypesSupported{
			SerialConnectTypesSupported.SerialConnectTypesSupported_SERIAL_CONNECT_TYPES_SUPPORTED_TELNET,
			SerialConnectTypesSupported.SerialConnectTypesSupported_SERIAL_CONNECT_TYPES_SUPPORTED_SSH,
			SerialConnectTypesSupported.SerialConnectTypesSupported_SERIAL_CONNECT_TYPES_SUPPORTED_IP_M_I,
		},
	},
	CommandShell: &CommandShell.CommandShell{
		ServiceEnabled:        proto.Bool(true),
		MaxConcurrentSessions: proto.Int32(4),
		ConnectTypesSupported: []CommandConnectTypesSupported.CommandConnectTypesSupported{
			CommandConnectTypesSupported.CommandConnectTypesSupported_COMMAND_CONNECT_TYPES_SUPPORTED_TELNET,
			CommandConnectTypesSupported.CommandConnectTypesSupported_COMMAND_CONNECT_TYPES_SUPPORTED_SSH,
		},
	},
	FirmwareVersion: proto.String("1.45.455b66-rev4"),
	AdditionalFirmwareVersions: &AdditionalVersions.AdditionalVersions{
		Bootloader: proto.String("v2022.01"),
		Kernel:     proto.String("Linux 5.13.0-30-generic arm71"),
	},
	NetworkProtocol:       &odata.Id{Id: "/redfish/v1/Managers/BMC/NetworkProtocol"},
	EthernetInterfaces:    &odata.Id{Id: "/redfish/v1/Managers/BMC/EthernetInterfaces"},
	HostInterfaces:        &odata.Id{Id: "/redfish/v1/Managers/BMC/HostInterfaces"},
	SerialInterfaces:      &odata.Id{Id: "/redfish/v1/Managers/BMC/SerialInterfaces"},
	LogServices:           &odata.Id{Id: "/redfish/v1/Managers/BMC/LogServices"},
	DedicatedNetworkPorts: &odata.Id{Id: "/redfish/v1/Managers/BMC/DedicatedNetworkPorts"},
	SecurityPolicy:        &odata.Id{Id: "/redfish/v1/Managers/BMC/SecurityPolicy"},
	// Skipping links
	// Skipping Actions
	Odataid: &odata.Id{Id: "/redfish/v1/Managers/BMC"},
}

var demoSystemProto ComputerSystem.ComputerSystem = ComputerSystem.ComputerSystem{
	Odatatype:    &odata.Type{Type: "#ComputerSystem.v1_25_0.ComputerSystem"},
	Id:           &Resource.Id{Id: proto.String("437XR1138R2")},
	Name:         &Resource.Name{Name: proto.String("WebFrontEnd483")},
	SystemType:   SystemType.SystemType_SYSTEM_TYPE_PHYSICAL.Enum(),
	AssetTag:     proto.String("Chicago-45Z-2381"),
	Manufacturer: proto.String("Contoso"),
	Model:        proto.String("3500"),
	SubModel:     proto.String("RX"),
	Sku:          proto.String("8675309"),
	SerialNumber: proto.String("437XR1138R2"),
	PartNumber:   proto.String("224071-J23"),
	Description:  &Resource.Description{Description: proto.String("Web Front End node")},
	Uuid:         &Resource.UUID{Uuid: proto.String("38947555-7742-3448-3784-823347823834")},
	HostName:     proto.String("web483"),
	Status: &Resource.Status{
		State:        Resource.State_STATE_ENABLED.Enum(),
		Health:       Resource.Health_HEALTH_OK.Enum(),
		HealthRollup: Resource.Health_HEALTH_OK.Enum(),
	},
	HostingRoles: []HostingRole.HostingRole{
		HostingRole.HostingRole_HOSTING_ROLE_APPLICATION_SERVER,
	},
	IndicatorLed: IndicatorLED.IndicatorLED_INDICATOR_LED_OFF.Enum(),
	PowerState:   Resource.PowerState_POWER_STATE_ON.Enum(),
	Boot: &Boot.Boot{
		BootSourceOverrideEnabled:    BootSourceOverrideEnabled.BootSourceOverrideEnabled_BOOT_SOURCE_OVERRIDE_ENABLED_ONCE.Enum(),
		BootSourceOverrideTarget:     BootSource.BootSource_BOOT_SOURCE_PXE.Enum(),
		BootSourceOverrideMode:       BootSourceOverrideMode.BootSourceOverrideMode_BOOT_SOURCE_OVERRIDE_MODE_U_E_F_I.Enum(),
		UefiTargetBootSourceOverride: proto.String("/0x31/0x33/0x01/0x01"),
	},
	TrustedModules: []*TrustedModules.TrustedModules{
		{
			FirmwareVersion: proto.String("1.13b"),
			InterfaceType:   InterfaceType.InterfaceType_INTERFACE_TYPE_T_P_M1_2.Enum(),
			Status: &Resource.Status{
				State:  Resource.State_STATE_ENABLED.Enum(),
				Health: Resource.Health_HEALTH_OK.Enum(),
			},
		},
	},
	BootProgress: &BootProgress.BootProgress{
		LastState:           BootProgressTypes.BootProgressTypes_BOOT_PROGRESS_TYPES_O_S_RUNNING.Enum(),
		LastStateTime:       proto.String("2021-03-13T04:14:13+06:00"),
		LastBootTimeSeconds: proto.Float32(676),
	},
	LastResetTime: proto.String("2021-03-13T04:02:57+06:00"),
	BiosVersion:   proto.String("P79 v1.45 (12/06/2017)"),
	ProcessorSummary: &ProcessorSummary.ProcessorSummary{
		Count:                 proto.Int32(2),
		Model:                 proto.String("Multi-Core Intel(R) Xeon(R) processor 7xxx Series"),
		LogicalProcessorCount: proto.Int32(16),
		CoreCount:             proto.Int32(8),
		Status: &Resource.Status{
			State:        Resource.State_STATE_ENABLED.Enum(),
			Health:       Resource.Health_HEALTH_OK.Enum(),
			HealthRollup: Resource.Health_HEALTH_OK.Enum(),
		},
	},
	MemorySummary: &MemorySummary.MemorySummary{
		TotalSystemMemoryGiB:           proto.Float32(96),
		TotalSystemPersistentMemoryGiB: proto.Float32(0),
		MemoryMirroring:                MemoryMirroring.MemoryMirroring_MEMORY_MIRRORING_NONE.Enum(),
		Status: &Resource.Status{
			State:        Resource.State_STATE_ENABLED.Enum(),
			Health:       Resource.Health_HEALTH_OK.Enum(),
			HealthRollup: Resource.Health_HEALTH_OK.Enum(),
		},
	},
	Bios:                &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2/Bios"},
	SecureBoot:          &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2/SecureBoot"},
	Processors:          &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2/Processors"},
	Memory:              &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2/Memory"},
	EthernetInterfaces:  &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2/EthernetInterfaces"},
	SimpleStorage:       &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2/SimpleStorage"},
	LogServices:         &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2/LogServices"},
	GraphicsControllers: &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2/GraphicsControllers"},
	UsbControllers:      &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2/USBControllers"},
	Certificates:        &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2/Certificates"},
	VirtualMedia:        &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2/VirtualMedia"},
	Odataid:             &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2"},
}

// Notable for being almost entirely enums and integers
// This should be a good case for demonstrating protobuf encoding benefit
var demoMemoryProto Memory.Memory = Memory.Memory{
	Odatatype:        &odata.Type{Type: "#Memory.v1_21_0.Memory"},
	Id:               &Resource.Id{Id: proto.String("DIMM1")},
	Name:             &Resource.Name{Name: proto.String("DIMM Slot 1")},
	RankCount:        proto.Int32(2),
	MaxTDPMilliWatts: []int32{12000},
	CapacityMiB:      proto.Int32(32768),
	DataWidthBits:    proto.Int32(64),
	BusWidthBits:     proto.Int32(72),
	ErrorCorrection:  ErrorCorrection.ErrorCorrection_ERROR_CORRECTION_MULTI_BIT_E_C_C.Enum(),
	MemoryLocation: &MemoryLocation.MemoryLocation{
		Socket:           proto.Int32(1),
		MemoryController: proto.Int32(1),
		Channel:          proto.Int32(1),
		Slot:             proto.Int32(1),
	},
	Location: &Resource.Location{
		PartLocation: &Resource.PartLocation{
			ServiceLabel:         proto.String("DIMM 1"),
			LocationType:         Resource.LocationType_LOCATION_TYPE_SLOT.Enum(),
			LocationOrdinalValue: proto.Int32(0),
		},
	},
	MemoryType:       MemoryType.MemoryType_MEMORY_TYPE_D_R_A_M.Enum(),
	MemoryDeviceType: MemoryDeviceType.MemoryDeviceType_MEMORY_DEVICE_TYPE_D_D_R4.Enum(),
	BaseModuleType:   BaseModuleType.BaseModuleType_BASE_MODULE_TYPE_R_D_I_M_M.Enum(),
	MemoryMedia: []MemoryMedia.MemoryMedia{
		MemoryMedia.MemoryMedia_MEMORY_MEDIA_D_R_A_M,
	},
	Status: &Resource.Status{
		State:  Resource.State_STATE_ENABLED.Enum(),
		Health: Resource.Health_HEALTH_OK.Enum(),
	},
	EnvironmentMetrics: &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2/Memory/DIMM1/EnvironmentMetrics"},
	Odataid:            &odata.Id{Id: "/redfish/v1/Systems/437XR1138R2/Memory/DIMM1"},
}

// Non protobuf structs, generated to ensure not using interface{}
// Generated using https://transform.tools/json-to-go

type demoServiceRootStruct struct {
	OdataID struct {
		ID string `json:"id"`
	} `json:"@odata.id"`
	OdataType struct {
		Type string `json:"type"`
	} `json:"@odata.type"`
	AccountService struct {
		ID string `json:"id"`
	} `json:"AccountService"`
	CertificateService struct {
		ID string `json:"id"`
	} `json:"CertificateService"`
	Chassis struct {
		ID string `json:"id"`
	} `json:"Chassis"`
	ComponentIntegrity struct {
		ID string `json:"id"`
	} `json:"ComponentIntegrity"`
	EventService struct {
		ID string `json:"id"`
	} `json:"EventService"`
	ID struct {
		ID string `json:"Id"`
	} `json:"Id"`
	KeyService struct {
		ID string `json:"id"`
	} `json:"KeyService"`
	Links struct {
		Sessions struct {
			ID string `json:"id"`
		} `json:"Sessions"`
	} `json:"Links"`
	Managers struct {
		ID string `json:"id"`
	} `json:"Managers"`
	Name struct {
		Name string `json:"Name"`
	} `json:"Name"`
	ProtocolFeaturesSupported struct {
		ExcerptQuery bool `json:"ExcerptQuery"`
		ExpandQuery  struct {
			ExpandAll bool `json:"ExpandAll"`
			Levels    bool `json:"Levels"`
			Links     bool `json:"Links"`
			MaxLevels int  `json:"MaxLevels"`
			NoLinks   bool `json:"NoLinks"`
		} `json:"ExpandQuery"`
		FilterQuery     bool `json:"FilterQuery"`
		OnlyMemberQuery bool `json:"OnlyMemberQuery"`
		SelectQuery     bool `json:"SelectQuery"`
	} `json:"ProtocolFeaturesSupported"`
	RedfishVersion string `json:"RedfishVersion"`
	Registries     struct {
		ID string `json:"id"`
	} `json:"Registries"`
	SessionService struct {
		ID string `json:"id"`
	} `json:"SessionService"`
	Systems struct {
		ID string `json:"id"`
	} `json:"Systems"`
	Tasks struct {
		ID string `json:"id"`
	} `json:"Tasks"`
	UUID          string `json:"UUID"`
	UpdateService struct {
		ID string `json:"id"`
	} `json:"UpdateService"`
}

type demoAccountServiceStruct struct {
	OdataID struct {
		ID string `json:"id"`
	} `json:"@odata.id"`
	OdataType struct {
		Type string `json:"type"`
	} `json:"@odata.type"`
	AccountLockoutCounterResetAfter   int  `json:"AccountLockoutCounterResetAfter"`
	AccountLockoutCounterResetEnabled bool `json:"AccountLockoutCounterResetEnabled"`
	AccountLockoutDuration            int  `json:"AccountLockoutDuration"`
	AccountLockoutThreshold           int  `json:"AccountLockoutThreshold"`
	Accounts                          struct {
		ID string `json:"id"`
	} `json:"Accounts"`
	ActiveDirectory struct {
		AccountProviderType string `json:"AccountProviderType"`
		Authentication      struct {
			AuthenticationType string `json:"AuthenticationType"`
		} `json:"Authentication"`
		RemoteRoleMapping []struct {
			LocalAccountTypes []string `json:"LocalAccountTypes"`
			LocalRole         string   `json:"LocalRole"`
			RemoteGroup       string   `json:"RemoteGroup,omitempty"`
			RemoteUser        string   `json:"RemoteUser,omitempty"`
		} `json:"RemoteRoleMapping"`
		ServiceAddresses []string `json:"ServiceAddresses"`
		ServiceEnabled   bool     `json:"ServiceEnabled"`
	} `json:"ActiveDirectory"`
	AdditionalExternalAccountProviders struct {
		ID string `json:"id"`
	} `json:"AdditionalExternalAccountProviders"`
	AuthFailureLoggingThreshold int `json:"AuthFailureLoggingThreshold"`
	Description                 struct {
		Description string `json:"Description"`
	} `json:"Description"`
	EnforcePasswordHistoryCount int `json:"EnforcePasswordHistoryCount"`
	ID                          struct {
		ID string `json:"Id"`
	} `json:"Id"`
	LDAP struct {
		AccountProviderType string `json:"AccountProviderType"`
		Authentication      struct {
			AuthenticationType string `json:"AuthenticationType"`
			Password           string `json:"Password"`
			Username           string `json:"Username"`
		} `json:"Authentication"`
		LDAPService struct {
			SearchSettings struct {
				BaseDistinguishedNames []string `json:"BaseDistinguishedNames"`
				EmailAttribute         string   `json:"EmailAttribute"`
				GroupsAttribute        string   `json:"GroupsAttribute"`
				UsernameAttribute      string   `json:"UsernameAttribute"`
			} `json:"SearchSettings"`
		} `json:"LDAPService"`
		RemoteRoleMapping []struct {
			LocalAccountTypes []string `json:"LocalAccountTypes"`
			LocalRole         string   `json:"LocalRole"`
			RemoteUser        string   `json:"RemoteUser"`
		} `json:"RemoteRoleMapping"`
		ServiceAddresses []string `json:"ServiceAddresses"`
		ServiceEnabled   bool     `json:"ServiceEnabled"`
	} `json:"LDAP"`
	LocalAccountAuth  string `json:"LocalAccountAuth"`
	MinPasswordLength int    `json:"MinPasswordLength"`
	MultiFactorAuth   struct {
		OneTimePasscode struct {
			Enabled bool `json:"Enabled"`
		} `json:"OneTimePasscode"`
	} `json:"MultiFactorAuth"`
	Name struct {
		Name string `json:"Name"`
	} `json:"Name"`
	OAuth2 struct {
		AccountProviderType string `json:"AccountProviderType"`
		OAuth2Service       struct {
			Audience                []string `json:"Audience"`
			Issuer                  string   `json:"Issuer"`
			Mode                    string   `json:"Mode"`
			OAuthServiceSigningKeys string   `json:"OAuthServiceSigningKeys"`
		} `json:"OAuth2Service"`
		ServiceAddresses []string `json:"ServiceAddresses"`
		ServiceEnabled   bool     `json:"ServiceEnabled"`
	} `json:"OAuth2"`
	OutboundConnections struct {
		ID string `json:"id"`
	} `json:"OutboundConnections"`
	RequireChangePasswordAction bool `json:"RequireChangePasswordAction"`
	Roles                       struct {
		ID string `json:"id"`
	} `json:"Roles"`
	ServiceEnabled bool `json:"ServiceEnabled"`
	Status         struct {
		Health string `json:"Health"`
		State  string `json:"State"`
	} `json:"Status"`
}

type demoManagerStruct struct {
	OdataID struct {
		ID string `json:"id"`
	} `json:"@odata.id"`
	OdataType struct {
		Type string `json:"type"`
	} `json:"@odata.type"`
	AdditionalFirmwareVersions struct {
		Bootloader string `json:"Bootloader"`
		Kernel     string `json:"Kernel"`
	} `json:"AdditionalFirmwareVersions"`
	CommandShell struct {
		ConnectTypesSupported []string `json:"ConnectTypesSupported"`
		MaxConcurrentSessions int      `json:"MaxConcurrentSessions"`
		ServiceEnabled        bool     `json:"ServiceEnabled"`
	} `json:"CommandShell"`
	DateTime              time.Time `json:"DateTime"`
	DateTimeLocalOffset   string    `json:"DateTimeLocalOffset"`
	DateTimeSource        string    `json:"DateTimeSource"`
	DedicatedNetworkPorts struct {
		ID string `json:"id"`
	} `json:"DedicatedNetworkPorts"`
	Description struct {
		Description string `json:"Description"`
	} `json:"Description"`
	EthernetInterfaces struct {
		ID string `json:"id"`
	} `json:"EthernetInterfaces"`
	FirmwareVersion  string `json:"FirmwareVersion"`
	GraphicalConsole struct {
		ConnectTypesSupported []string `json:"ConnectTypesSupported"`
		MaxConcurrentSessions int      `json:"MaxConcurrentSessions"`
		ServiceEnabled        bool     `json:"ServiceEnabled"`
	} `json:"GraphicalConsole"`
	HostInterfaces struct {
		ID string `json:"id"`
	} `json:"HostInterfaces"`
	ID struct {
		ID string `json:"Id"`
	} `json:"Id"`
	LogServices struct {
		ID string `json:"id"`
	} `json:"LogServices"`
	ManagerType string `json:"ManagerType"`
	Model       string `json:"Model"`
	Name        struct {
		Name string `json:"Name"`
	} `json:"Name"`
	NetworkProtocol struct {
		ID string `json:"id"`
	} `json:"NetworkProtocol"`
	PowerState     string `json:"PowerState"`
	SecurityPolicy struct {
		ID string `json:"id"`
	} `json:"SecurityPolicy"`
	SerialConsole struct {
		ConnectTypesSupported []string `json:"ConnectTypesSupported"`
		MaxConcurrentSessions int      `json:"MaxConcurrentSessions"`
		ServiceEnabled        bool     `json:"ServiceEnabled"`
	} `json:"SerialConsole"`
	SerialInterfaces struct {
		ID string `json:"id"`
	} `json:"SerialInterfaces"`
	ServiceEntryPointUUID struct {
		UUID string `json:"UUID"`
	} `json:"ServiceEntryPointUUID"`
	Status struct {
		Health string `json:"Health"`
		State  string `json:"State"`
	} `json:"Status"`
	UUID struct {
		UUID string `json:"UUID"`
	} `json:"UUID"`
}

type demoSystemStruct struct {
	OdataID struct {
		ID string `json:"id"`
	} `json:"@odata.id"`
	OdataType struct {
		Type string `json:"type"`
	} `json:"@odata.type"`
	AssetTag string `json:"AssetTag"`
	Bios     struct {
		ID string `json:"id"`
	} `json:"Bios"`
	BiosVersion string `json:"BiosVersion"`
	Boot        struct {
		BootSourceOverrideEnabled    string `json:"BootSourceOverrideEnabled"`
		BootSourceOverrideMode       string `json:"BootSourceOverrideMode"`
		BootSourceOverrideTarget     string `json:"BootSourceOverrideTarget"`
		UefiTargetBootSourceOverride string `json:"UefiTargetBootSourceOverride"`
	} `json:"Boot"`
	BootProgress struct {
		LastBootTimeSeconds int       `json:"LastBootTimeSeconds"`
		LastState           string    `json:"LastState"`
		LastStateTime       time.Time `json:"LastStateTime"`
	} `json:"BootProgress"`
	Certificates struct {
		ID string `json:"id"`
	} `json:"Certificates"`
	Description struct {
		Description string `json:"Description"`
	} `json:"Description"`
	EthernetInterfaces struct {
		ID string `json:"id"`
	} `json:"EthernetInterfaces"`
	GraphicsControllers struct {
		ID string `json:"id"`
	} `json:"GraphicsControllers"`
	HostName     string   `json:"HostName"`
	HostingRoles []string `json:"HostingRoles"`
	ID           struct {
		ID string `json:"Id"`
	} `json:"Id"`
	IndicatorLED  string    `json:"IndicatorLED"`
	LastResetTime time.Time `json:"LastResetTime"`
	LogServices   struct {
		ID string `json:"id"`
	} `json:"LogServices"`
	Manufacturer string `json:"Manufacturer"`
	Memory       struct {
		ID string `json:"id"`
	} `json:"Memory"`
	MemorySummary struct {
		MemoryMirroring string `json:"MemoryMirroring"`
		Status          struct {
			Health       string `json:"Health"`
			HealthRollup string `json:"HealthRollup"`
			State        string `json:"State"`
		} `json:"Status"`
		TotalSystemMemoryGiB           int `json:"TotalSystemMemoryGiB"`
		TotalSystemPersistentMemoryGiB int `json:"TotalSystemPersistentMemoryGiB"`
	} `json:"MemorySummary"`
	Model string `json:"Model"`
	Name  struct {
		Name string `json:"Name"`
	} `json:"Name"`
	PartNumber       string `json:"PartNumber"`
	PowerState       string `json:"PowerState"`
	ProcessorSummary struct {
		CoreCount             int    `json:"CoreCount"`
		Count                 int    `json:"Count"`
		LogicalProcessorCount int    `json:"LogicalProcessorCount"`
		Model                 string `json:"Model"`
		Status                struct {
			Health       string `json:"Health"`
			HealthRollup string `json:"HealthRollup"`
			State        string `json:"State"`
		} `json:"Status"`
	} `json:"ProcessorSummary"`
	Processors struct {
		ID string `json:"id"`
	} `json:"Processors"`
	SKU        string `json:"SKU"`
	SecureBoot struct {
		ID string `json:"id"`
	} `json:"SecureBoot"`
	SerialNumber  string `json:"SerialNumber"`
	SimpleStorage struct {
		ID string `json:"id"`
	} `json:"SimpleStorage"`
	Status struct {
		Health       string `json:"Health"`
		HealthRollup string `json:"HealthRollup"`
		State        string `json:"State"`
	} `json:"Status"`
	SubModel       string `json:"SubModel"`
	SystemType     string `json:"SystemType"`
	TrustedModules []struct {
		FirmwareVersion string `json:"FirmwareVersion"`
		InterfaceType   string `json:"InterfaceType"`
		Status          struct {
			Health string `json:"Health"`
			State  string `json:"State"`
		} `json:"Status"`
	} `json:"TrustedModules"`
	USBControllers struct {
		ID string `json:"id"`
	} `json:"USBControllers"`
	UUID struct {
		UUID string `json:"UUID"`
	} `json:"UUID"`
	VirtualMedia struct {
		ID string `json:"id"`
	} `json:"VirtualMedia"`
}

type demoMemoryStruct struct {
	OdataID struct {
		ID string `json:"id"`
	} `json:"@odata.id"`
	OdataType struct {
		Type string `json:"type"`
	} `json:"@odata.type"`
	BaseModuleType     string `json:"BaseModuleType"`
	BusWidthBits       int    `json:"BusWidthBits"`
	CapacityMiB        int    `json:"CapacityMiB"`
	DataWidthBits      int    `json:"DataWidthBits"`
	EnvironmentMetrics struct {
		ID string `json:"id"`
	} `json:"EnvironmentMetrics"`
	ErrorCorrection string `json:"ErrorCorrection"`
	ID              struct {
		ID string `json:"Id"`
	} `json:"Id"`
	Location struct {
		PartLocation struct {
			LocationOrdinalValue int    `json:"LocationOrdinalValue"`
			LocationType         string `json:"LocationType"`
			ServiceLabel         string `json:"ServiceLabel"`
		} `json:"PartLocation"`
	} `json:"Location"`
	MaxTDPMilliWatts []int  `json:"MaxTDPMilliWatts"`
	MemoryDeviceType string `json:"MemoryDeviceType"`
	MemoryLocation   struct {
		Channel          int `json:"Channel"`
		MemoryController int `json:"MemoryController"`
		Slot             int `json:"Slot"`
		Socket           int `json:"Socket"`
	} `json:"MemoryLocation"`
	MemoryMedia []string `json:"MemoryMedia"`
	MemoryType  string   `json:"MemoryType"`
	Name        struct {
		Name string `json:"Name"`
	} `json:"Name"`
	RankCount int `json:"RankCount"`
	Status    struct {
		Health string `json:"Health"`
		State  string `json:"State"`
	} `json:"Status"`
}
