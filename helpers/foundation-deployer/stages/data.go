// Copyright 2023 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package stages

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"time"

	"github.com/gruntwork-io/terratest/modules/logger"
	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/mitchellh/go-testing-interface"

	"github.com/terraform-google-modules/terraform-example-foundation/helpers/foundation-deployer/utils"
)

const (
	PoliciesRepo              = "gcp-policies"
	BootstrapRepo             = "gcp-bootstrap"
	OrgRepo                   = "gcp-org"
	EnvironmentsRepo          = "gcp-environments"
	NetworksRepo              = "gcp-networks"
	ProjectsRepo              = "gcp-projects"
	AppInfraRepo              = "bu1-example-app"
	BootstrapStep             = "0-bootstrap"
	OrgStep                   = "1-org"
	EnvironmentsStep          = "2-environments"
	HubAndSpokeStep           = "3-networks-hub-and-spoke"
	SvpcStep                  = "3-networks-svpc"
	ProjectsStep              = "4-projects"
	AppInfraStep              = "5-app-infra"
	MaxErrorRetries           = 2
	TimeBetweenErrorRetries   = 2 * time.Minute
	MaxBuildRetries           = 40
	BuildTypeCBCSR            = "cb"
	BuildTypeGiHub            = "github"
	BuildTypeGitLab           = "gitlab"
	BuildTypeLocal            = "local"
	CloudBuildProjectIdOutput = "cloudbuild_project_id"
	CICDProjectIdOutput       = "cicd_project_id"
	DefaultUniverseDomain     = "googleapis.com"
)

type CommonConf struct {
	FoundationPath       string
	CheckoutPath         string
	PolicyPath           string
	ValidatorProject     string
	BuildType            string
	EnableHubAndSpoke    bool
	DisablePrompt        bool
	Logger               *logger.Logger
	GitToken             string
	ProductionOnlyDeploy bool
}

func (c *CommonConf) IsLocalBuild() bool {
	return c.BuildType == BuildTypeLocal
}

type StageConf struct {
	Stage               string
	StageSA             string
	CICDProject         string
	DefaultRegion       string
	Step                string
	Repo                string
	CustomTargetDirPath string
	GitConf             utils.GitRepo
	HasLocalStep        bool
	GroupingUnits       []string
	Envs                []string
	LocalSteps          []string
	BuildType           string
	Executor            Executor
}

type BootstrapOutputs struct {
	RemoteStateBucket         string
	RemoteStateBucketProjects string
	CICDProject               string
	DefaultRegion             string
	NetworkSA                 string
	ProjectsSA                string
	EnvsSA                    string
	OrgSA                     string
	BootstrapSA               string
	RequiredGroups            map[string]string
}

type InfraPipelineOutputs struct {
	RemoteStateBucket            string
	InfraPipeProj                string
	CICDProjectID                string
	DefaultRegion                string
	TerraformSA                  string
	StateBucket                  string
	ImageName                    string
	BootstrapCloudbuildProjectID string
}

// ServerAddress is the element for TargetNameServerAddresses
type ServerAddress struct {
	Ipv4Address    string `cty:"ipv4_address"`
	ForwardingPath string `cty:"forwarding_path"`
}

type RequiredGroups struct {
	GroupOrgAdmins     string `cty:"group_org_admins"`
	GroupBillingAdmins string `cty:"group_billing_admins"`
	BillingDataUsers   string `cty:"billing_data_users"`
	AuditDataUsers     string `cty:"audit_data_users"`
}

type OptionalGroups struct {
	GcpSecurityReviewer   *string `cty:"gcp_security_reviewer"`
	GcpNetworkViewer      *string `cty:"gcp_network_viewer"`
	GcpSccAdmin           *string `cty:"gcp_scc_admin"`
	GcpGlobalSecretsAdmin *string `cty:"gcp_global_secrets_admin"`
	GcpKmsAdmin           *string `cty:"gcp_kms_admin"`
}

type Groups struct {
	CreateRequiredGroups *bool           `cty:"create_required_groups"`
	CreateOptionalGroups *bool           `cty:"create_optional_groups"`
	BillingProject       *string         `cty:"billing_project"`
	RequiredGroups       RequiredGroups  `cty:"required_groups"`
	OptionalGroups       *OptionalGroups `cty:"optional_groups"`
}

type GcpGroups struct {
	SecurityReviewer   *string `cty:"security_reviewer"`
	NetworkViewer      *string `cty:"network_viewer"`
	SccAdmin           *string `cty:"scc_admin"`
	GlobalSecretsAdmin *string `cty:"global_secrets_admin"`
	KmsAdmin           *string `cty:"kms_admin"`
}

type GitRepos struct {
	Owner        string  `cty:"owner"`
	Bootstrap    string  `cty:"bootstrap"`
	Organization string  `cty:"organization"`
	Environments string  `cty:"environments"`
	Networks     string  `cty:"networks"`
	Projects     string  `cty:"projects"`
	AppInfra     *string `cty:"app_infra"`
	CICDRunner   *string `cty:"cicd_runner"`
}

type GitHubRepos struct {
	Owner        string `cty:"owner"`
	Bootstrap    string `cty:"bootstrap"`
	Organization string `cty:"organization"`
	Environments string `cty:"environments"`
	Networks     string `cty:"networks"`
	Projects     string `cty:"projects"`
}

type GitLabRepos struct {
	Owner        string `cty:"owner"`
	Bootstrap    string `cty:"bootstrap"`
	Organization string `cty:"organization"`
	Environments string `cty:"environments"`
	Networks     string `cty:"networks"`
	Projects     string `cty:"projects"`
	CICDRunner   string `cty:"cicd_runner"`
}

type AvailableUniverseServices struct {
	BillingBudget     *bool `cty:"billing_budget"`
	SecurityCenter    *bool `cty:"security_center"`
	ServiceNetworking *bool `cty:"service_networking"`
	StorageApi        *bool `cty:"storage_api"`
	Admin             *bool `cty:"admin"`
	AppEngine         *bool `cty:"appengine"`
	AssuredWorkloads  *bool `cty:"assured_workloads"`
	CloudBuild        *bool `cty:"cloud_build"`
	CloudAsset        *bool `cty:"cloud_asset"`
	SecretManager     *bool `cty:"secret_manager"`
	MultiRegion       *bool `cty:"multi_region"`
}

// GlobalTFVars contains all the configuration for the deploy
type GlobalTFVars struct {
	OrgID                                 string                     `hcl:"org_id"`
	BillingAccount                        string                     `hcl:"billing_account"`
	DefaultRegion                         string                     `hcl:"default_region"`
	DefaultRegion2                        string                     `hcl:"default_region_2"`
	DefaultRegionGCS                      string                     `hcl:"default_region_gcs"`
	DefaultRegionKMS                      string                     `hcl:"default_region_kms"`
	ParentFolder                          *string                    `hcl:"parent_folder"`
	Domain                                string                     `hcl:"domain"`
	DomainsToAllow                        *[]string                  `hcl:"domains_to_allow"`
	PrincipalSetOrgIds                    *[]string                  `hcl:"principal_set_org_ids"`
	RequiredEgressRulesAppInfraDryRun     *bool                      `hcl:"required_egress_rules_app_infra_dry_run"`
	RequiredIngressRulesAppInfraDryRun    *bool                      `hcl:"required_ingress_rules_app_infra_dry_run"`
	EssentialContactsDomains              []string                   `hcl:"essential_contacts_domains_to_allow"`
	PerimeterAdditionalMembers            []string                   `hcl:"perimeter_additional_members"`
	TargetNameServerAddresses             []ServerAddress            `hcl:"target_name_server_addresses"`
	SccNotificationName                   string                     `hcl:"scc_notification_name"`
	ProjectPrefix                         *string                    `hcl:"project_prefix"`
	FolderPrefix                          *string                    `hcl:"folder_prefix"`
	BucketForceDestroy                    *bool                      `hcl:"bucket_force_destroy"`
	BucketTfstateKmsForceDestroy          *bool                      `hcl:"bucket_tfstate_kms_force_destroy"`
	WorkflowDeletionProtection            *bool                      `hcl:"workflow_deletion_protection"`
	AuditLogsTableDeleteContentsOnDestroy *bool                      `hcl:"audit_logs_table_delete_contents_on_destroy"`
	EnableSccResourcesInTerraform         *bool                      `hcl:"enable_scc_resources_in_terraform"`
	LogExportStorageForceDestroy          *bool                      `hcl:"log_export_storage_force_destroy"`
	LogExportStorageLocation              string                     `hcl:"log_export_storage_location"`
	BillingExportDatasetLocation          string                     `hcl:"billing_export_dataset_location"`
	EnableHubAndSpoke                     bool                       `hcl:"enable_hub_and_spoke"`
	EnableHubAndSpokeTransitivity         bool                       `hcl:"enable_hub_and_spoke_transitivity"`
	CreateUniqueTagKey                    bool                       `hcl:"create_unique_tag_key"`
	LocationKMS                           string                     `hcl:"location_kms"`
	LocationGCS                           string                     `hcl:"location_gcs"`
	CodeCheckoutPath                      string                     `hcl:"code_checkout_path"`
	FoundationCodePath                    string                     `hcl:"foundation_code_path"`
	ValidatorProjectID                    *string                    `hcl:"validator_project_id"`
	Groups                                Groups                     `hcl:"groups"`
	InitialGroupConfig                    *string                    `hcl:"initial_group_config"`
	FolderDeletionProtection              *bool                      `hcl:"folder_deletion_protection"`
	ProjectDeletionPolicy                 string                     `hcl:"project_deletion_policy"`
	BuildType                             string                     `hcl:"build_type"`
	GitRepos                              *GitRepos                  `hcl:"git_repos"`
	ProductionOnlyDeploy                  *bool                      `hcl:"production_only_deploy,optional"`
	UniversePrefix                        *string                    `hcl:"universe_prefix"`
	UniverseDomain                        *string                    `hcl:"universe_domain"`
	PkgDevDomain                          *string                    `hcl:"pkg_dev_domain"`
	EnableGcrDns                          *bool                      `hcl:"enable_gcr_dns"`
	AllowAdditionalMemberTypes            *bool                      `hcl:"allow_additional_member_types"`
	AvailableUniverseServices             *AvailableUniverseServices `hcl:"available_universe_services"`
	MachineType                           *string                    `hcl:"machine_type"`
	DiskType                              *string                    `hcl:"disk_type"`
	SourceImage                           *string                    `hcl:"source_image"`
	CustomTeeImageReference               string                     `hcl:"custom_tee_image_reference,optional"`
	ConfidentialImageDigest               string                     `hcl:"confidential_image_digest,optional"`
	ConfidentialInstanceZone              *string                    `hcl:"confidential_instance_zone,optional"`
	EnableConfidentialSpace               *bool                      `hcl:"enable_confidential_space,optional"`
}

// HasValidatorProj checks if a Validator Project was provided
func (g GlobalTFVars) HasValidatorProj() bool {
	return g.ValidatorProjectID != nil && *g.ValidatorProjectID != "" && *g.ValidatorProjectID != "EXISTING_PROJECT_ID"
}
func (g GlobalTFVars) IsDefaultUniverse() bool {
	if g.UniverseDomain == nil || *g.UniverseDomain == "" {
		return true
	}
	return *g.UniverseDomain == DefaultUniverseDomain
}

// IsProdOnly checks if production only deploy is enabled
func (g GlobalTFVars) IsProdOnly() bool {
	return g.ProductionOnlyDeploy != nil && *g.ProductionOnlyDeploy
}

// IsConfidentialSpaceEnabled checks if Confidential Space is enabled (defaults to true)
func (g GlobalTFVars) IsConfidentialSpaceEnabled() bool {
	if g.EnableConfidentialSpace != nil {
		return *g.EnableConfidentialSpace
	}
	return true
}

// HasGroupsCreation checks if Groups creation is enabled
func (g GlobalTFVars) HasGroupsCreation() bool {
	return g.HasRequiredGroupsCreation() || g.HasOptionalGroupsCreation()
}

// HasRequiredGroupsCreation checks if Required Groups creation is enabled
func (g GlobalTFVars) HasRequiredGroupsCreation() bool {
	return (*g.Groups.CreateRequiredGroups)
}

// HasOptionalGroupsCreation checks if Optional Groups creation is enabled
func (g GlobalTFVars) HasOptionalGroupsCreation() bool {
	return (*g.Groups.CreateOptionalGroups)
}

// CheckString checks if any of the string fields in the GlobalTFVars has the given string
func (g GlobalTFVars) CheckString(s string) {
	f := reflect.ValueOf(g)
	for i := 0; i < f.NumField(); i++ {
		if f.Field(i).Kind() == reflect.String && f.Field(i).Interface() == s {
			fmt.Printf("# Replace value '%s' for input '%s'\n", s, f.Type().Field(i).Tag.Get("hcl"))
		}
	}
}

type BootstrapTfvars struct {
	OrgID                        string                     `hcl:"org_id"`
	BillingAccount               string                     `hcl:"billing_account"`
	DefaultRegion                string                     `hcl:"default_region"`
	DefaultRegion2               string                     `hcl:"default_region_2"`
	DefaultRegionGCS             string                     `hcl:"default_region_gcs"`
	DefaultRegionKMS             string                     `hcl:"default_region_kms"`
	ParentFolder                 *string                    `hcl:"parent_folder"`
	ProjectPrefix                *string                    `hcl:"project_prefix"`
	FolderPrefix                 *string                    `hcl:"folder_prefix"`
	BucketForceDestroy           *bool                      `hcl:"bucket_force_destroy"`
	BucketTfstateKmsForceDestroy *bool                      `hcl:"bucket_tfstate_kms_force_destroy"`
	WorkflowDeletionProtection   *bool                      `hcl:"workflow_deletion_protection"`
	Groups                       Groups                     `hcl:"groups"`
	InitialGroupConfig           *string                    `hcl:"initial_group_config"`
	FolderDeletionProtection     *bool                      `hcl:"folder_deletion_protection"`
	ProjectDeletionPolicy        string                     `hcl:"project_deletion_policy"`
	GitHubRepos                  *GitHubRepos               `hcl:"gh_repos"`
	GitLabRepos                  *GitLabRepos               `hcl:"gl_repos"`
	UniversePrefix               *string                    `hcl:"universe_prefix"`
	UniverseDomain               *string                    `hcl:"universe_domain"`
	AvailableUniverseServices    *AvailableUniverseServices `hcl:"available_universe_services"`
}

type OrgTfvars struct {
	AccessContextManagerPolicyID          string    `hcl:"access_context_manager_policy_id"`
	PerimeterAdditionalMembers            []string  `hcl:"perimeter_additional_members"`
	DomainsToAllow                        *[]string `hcl:"domains_to_allow"`
	PrincipalSetOrgIds                    *[]string `hcl:"principal_set_org_ids"`
	EssentialContactsDomains              []string  `hcl:"essential_contacts_domains_to_allow"`
	RequiredEgressRulesAppInfraDryRun     *bool     `hcl:"required_egress_rules_app_infra_dry_run"`
	RequiredIngressRulesAppInfraDryRun    *bool     `hcl:"required_ingress_rules_app_infra_dry_run"`
	SccNotificationName                   string    `hcl:"scc_notification_name"`
	RemoteStateBucket                     string    `hcl:"remote_state_bucket"`
	EnableHubAndSpoke                     bool      `hcl:"enable_hub_and_spoke"`
	CreateACMAPolicy                      bool      `hcl:"create_access_context_manager_access_policy"`
	CreateUniqueTagKey                    bool      `hcl:"create_unique_tag_key"`
	AuditLogsTableDeleteContentsOnDestroy *bool     `hcl:"audit_logs_table_delete_contents_on_destroy"`
	EnableSccResourcesInTerraform         *bool     `hcl:"enable_scc_resources_in_terraform"`
	LogExportStorageForceDestroy          *bool     `hcl:"log_export_storage_force_destroy"`
	LogExportStorageLocation              string    `hcl:"log_export_storage_location"`
	BillingExportDatasetLocation          string    `hcl:"billing_export_dataset_location"`
	GcpGroups                             GcpGroups `hcl:"gcp_groups"`
	FolderDeletionProtection              *bool     `hcl:"folder_deletion_protection"`
	ProjectDeletionPolicy                 string    `hcl:"project_deletion_policy"`
	AllowAdditionalMemberTypes            *bool     `hcl:"allow_additional_member_types"`
	ProductionOnlyDeploy                  *bool     `hcl:"production_only_deploy"`
}

type EnvsTfvars struct {
	RemoteStateBucket        string `hcl:"remote_state_bucket"`
	FolderDeletionProtection *bool  `hcl:"folder_deletion_protection"`
	ProjectDeletionPolicy    string `hcl:"project_deletion_policy"`
}

type NetCommonTfvars struct {
	Domain                        string `hcl:"domain"`
	RemoteStateBucket             string `hcl:"remote_state_bucket"`
	EnableHubAndSpokeTransitivity *bool  `hcl:"enable_hub_and_spoke_transitivity"`
}

type NetSharedTfvars struct {
	TargetNameServerAddresses []ServerAddress `hcl:"target_name_server_addresses"`
}

type NetProductionTfvars struct {
	TargetNameServerAddresses []ServerAddress `hcl:"target_name_server_addresses"`
}

type ProjCommonTfvars struct {
	RemoteStateBucket string `hcl:"remote_state_bucket"`
}

type ProjSharedGitHubRepos struct {
	Owner string `cty:"owner" hcl:"owner"`
}

type ProjSharedGitLabRepos struct {
	Owner string `cty:"owner" hcl:"owner"`
}

type ProjSharedTfvars struct {
	DefaultRegion           string                 `hcl:"default_region"`
	ProjectDeletionPolicy   string                 `hcl:"project_deletion_policy"`
	GHRepos                 *ProjSharedGitHubRepos `hcl:"gh_repos"`
	GLRepos                 *ProjSharedGitLabRepos `hcl:"gl_repos"`
	EnableConfidentialSpace *bool                  `hcl:"enable_confidential_space"`
}

type ProjEnvTfvars struct {
	LocationKMS              string `hcl:"location_kms"`
	LocationGCS              string `hcl:"location_gcs"`
	FolderDeletionProtection *bool  `hcl:"folder_deletion_protection"`
	ProjectDeletionPolicy    string `hcl:"project_deletion_policy"`
	EnableConfidentialSpace  *bool  `hcl:"enable_confidential_space"`
}

type AppInfraCommonTfvars struct {
	InstanceRegion           string  `hcl:"instance_region"`
	RemoteStateBucket        string  `hcl:"remote_state_bucket"`
	ImageDigest              string  `hcl:"confidential_image_digest"`
	MachineType              *string `hcl:"machine_type"`
	DiskType                 *string `hcl:"disk_type"`
	SourceImage              *string `hcl:"source_image"`
	CustomTeeImageReference  string  `hcl:"custom_tee_image_reference"`
	ConfidentialInstanceZone *string `hcl:"confidential_instance_zone"`
	EnableConfidentialSpace  *bool   `hcl:"enable_confidential_space"`
}

type UniverseTfvars struct {
	UniverseDomain *string `hcl:"universe_domain"`
	PkgDevDomain   *string `hcl:"pkg_dev_domain"`
	EnableGcrDns   *bool   `hcl:"enable_gcr_dns"`
}

func GetBootstrapStepOutputs(t testing.TB, foundationPath string, buildType string) BootstrapOutputs {
	ctx := context.Background()
	options := &terraform.Options{
		TerraformDir: filepath.Join(foundationPath, "0-bootstrap"),
		Logger:       logger.Discard,
		NoColor:      true,
	}
	cicdProjectIDOutput := CloudBuildProjectIdOutput
	if buildType != BuildTypeCBCSR {
		cicdProjectIDOutput = CICDProjectIdOutput
	}

	return BootstrapOutputs{
		CICDProject:               terraform.OutputContext(t, ctx, options, cicdProjectIDOutput),
		RemoteStateBucket:         terraform.OutputContext(t, ctx, options, "gcs_bucket_tfstate"),
		RemoteStateBucketProjects: terraform.OutputContext(t, ctx, options, "projects_gcs_bucket_tfstate"),
		DefaultRegion:             terraform.OutputMapContext(t, ctx, options, "common_config")["default_region"],
		NetworkSA:                 terraform.OutputContext(t, ctx, options, "networks_step_terraform_service_account_email"),
		ProjectsSA:                terraform.OutputContext(t, ctx, options, "projects_step_terraform_service_account_email"),
		EnvsSA:                    terraform.OutputContext(t, ctx, options, "environment_step_terraform_service_account_email"),
		OrgSA:                     terraform.OutputContext(t, ctx, options, "organization_step_terraform_service_account_email"),
		BootstrapSA:               terraform.OutputContext(t, ctx, options, "bootstrap_step_terraform_service_account_email"),
		RequiredGroups:            terraform.OutputMapContext(t, ctx, options, "required_groups"),
	}
}

func GetInfraPipelineOutputs(t testing.TB, checkoutPath, workspace string) InfraPipelineOutputs {
	ctx := context.Background()
	options := &terraform.Options{
		TerraformDir: filepath.Join(checkoutPath, "gcp-projects", "business_unit_1", "shared"),
		Logger:       logger.Discard,
		NoColor:      true,
	}

	cicdProj := terraform.OutputContext(t, ctx, options, "cicd_project_id")
	cbProj := terraform.OutputContext(t, ctx, options, "cloudbuild_project_id")
	if cicdProj == "" {
		cicdProj = cbProj
	}
	infraPipeProj := cbProj
	if infraPipeProj == "" {
		infraPipeProj = cicdProj
	}

	return InfraPipelineOutputs{
		InfraPipeProj:                infraPipeProj,
		CICDProjectID:                cicdProj,
		DefaultRegion:                terraform.OutputContext(t, ctx, options, "default_region"),
		TerraformSA:                  terraform.OutputMapContext(t, ctx, options, "terraform_service_accounts")["bu1-example-app"],
		StateBucket:                  terraform.OutputMapContext(t, ctx, options, "state_buckets")["bu1-example-app"],
		ImageName:                    terraform.OutputContext(t, ctx, options, "image_name"),
		BootstrapCloudbuildProjectID: terraform.OutputContext(t, ctx, options, "bootstrap_cloudbuild_project_id"),
	}
}

// ReadGlobalTFVars reads the tfvars file that has all the configuration for the deploy
func ReadGlobalTFVars(file string) (GlobalTFVars, error) {
	var globalTfvars GlobalTFVars
	if file == "" {
		return globalTfvars, fmt.Errorf("tfvars file is required")
	}
	_, err := os.Stat(file)
	if os.IsNotExist(err) {
		return globalTfvars, fmt.Errorf("tfvars file '%s' does not exits", file)
	}
	err = utils.ReadTfvars(file, &globalTfvars)
	if err != nil {
		return globalTfvars, fmt.Errorf("failed to load tfvars file %s. Error: %s", file, err.Error())
	}
	return globalTfvars, nil
}

func GetNetworkStep(enableHubAndSpoke bool) string {
	if enableHubAndSpoke {
		return HubAndSpokeStep
	}
	return SvpcStep
}
