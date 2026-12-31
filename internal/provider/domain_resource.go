/*
 * SPDX-FileCopyrightText: The terraform-provider-migadu Authors
 * SPDX-License-Identifier: 0BSD
 */

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/metio/migadu-client.go/client"
	"github.com/metio/migadu-client.go/model"
	"github.com/metio/terraform-provider-migadu/internal/provider/custom_types"
)

var (
	_ resource.Resource                = (*DomainResource)(nil)
	_ resource.ResourceWithConfigure   = (*DomainResource)(nil)
	_ resource.ResourceWithImportState = (*DomainResource)(nil)
)

func NewDomainResource() resource.Resource { return &DomainResource{} }

type DomainResource struct {
	MigaduClient *client.MigaduClient
}

type DomainResourceModel struct {
	Name                             custom_types.DomainNameValue `tfsdk:"name"`
	ActivatedAt                      types.String                 `tfsdk:"activated_at"`
	DeactivatedAt                    types.String                 `tfsdk:"deactivated_at"`
	State                            types.String                 `tfsdk:"state"`
	Tags                             types.List                   `tfsdk:"tags"`
	Description                      types.String                 `tfsdk:"description"`
	CanSend                          types.Bool                   `tfsdk:"can_send"`
	CanReceive                       types.Bool                   `tfsdk:"can_receive"`
	CanAccess                        types.Bool                   `tfsdk:"can_access"`
	MXProxyEnabled                   types.Bool                   `tfsdk:"mx_proxy_enabled"`
	SpamAggressiveness               types.String                 `tfsdk:"spam_aggressiveness"`
	GreylistingEnabled               types.Bool                   `tfsdk:"greylisting_enabled"`
	SubjectRewritingEnabled          types.Bool                   `tfsdk:"subject_rewriting_enabled"`
	JunkSubjectKeywordSpam           types.Bool                   `tfsdk:"junk_subject_keyword_spam"`
	SenderDenylist                   types.List                   `tfsdk:"sender_denylist"`
	SenderAllowlist                  types.List                   `tfsdk:"sender_allowlist"`
	RecipientDenylist                types.List                   `tfsdk:"recipient_denylist"`
	CatchallDestinations             types.List                   `tfsdk:"catchall_destinations"`
	HostedDNS                        types.Bool                   `tfsdk:"hosted_dns"`
	CreateDefaultAddresses           types.Bool                   `tfsdk:"create_default_addresses"`
	MailboxDefaultIncomingLimit      types.Int64                  `tfsdk:"mailbox_default_incoming_limit"`
	MailboxDefaultOutgoingLimit      types.Int64                  `tfsdk:"mailbox_default_outgoing_limit"`
	MailboxDefaultStorageLimit       types.Int64                  `tfsdk:"mailbox_default_storage_limit"`
	MailboxDefaultSendingEnabled     types.Bool                   `tfsdk:"mailbox_default_sending_enabled"`
	MailboxDefaultReceivingEnabled   types.Bool                   `tfsdk:"mailbox_default_receiving_enabled"`
	MailboxDefaultIMAPEnabled        types.Bool                   `tfsdk:"mailbox_default_imap_enabled"`
	MailboxDefaultPOP3Enabled        types.Bool                   `tfsdk:"mailbox_default_pop3_enabled"`
	MailboxDefaultManageSieveEnabled types.Bool                   `tfsdk:"mailbox_default_managesieve_enabled"`
}

func (r *DomainResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + "_domain"
}

func (r *DomainResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	attributes := map[string]schema.Attribute{
		"name": schema.StringAttribute{
			Description: "The domain name. Changing it requires replacement.",
			Required:    true, CustomType: custom_types.DomainNameType{},
			Validators:    []validator.String{stringvalidator.LengthAtLeast(1)},
			PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
		},
		"create_default_addresses": schema.BoolAttribute{
			Description:   "Create standard addresses when creating the domain. Changing this requires replacement.",
			Optional:      true,
			PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
		},
	}
	for name, description := range map[string]string{
		"state": "Domain state.", "activated_at": "Activation time.", "deactivated_at": "Deactivation time.",
	} {
		attributes[name] = schema.StringAttribute{Description: description, Computed: true}
	}
	for name, description := range map[string]string{
		"can_send": "Whether the domain can send mail.", "can_receive": "Whether the domain can receive mail.",
		"can_access": "Whether the domain can access mail.",
	} {
		attributes[name] = schema.BoolAttribute{Description: description, Computed: true}
	}
	for name, description := range map[string]string{
		"description": "Domain description.", "spam_aggressiveness": "Spam filter aggressiveness.",
	} {
		attributes[name] = schema.StringAttribute{Description: description, Optional: true, Computed: true}
	}
	for name, description := range map[string]string{
		"mx_proxy_enabled": "Whether MX proxy is enabled.", "greylisting_enabled": "Whether greylisting is enabled.",
		"subject_rewriting_enabled": "Whether subject rewriting is enabled.", "junk_subject_keyword_spam": "Whether the spam keyword is added to junk subjects.",
		"hosted_dns":                          "Whether DNS is hosted by Migadu.",
		"mailbox_default_sending_enabled":     "Default mailbox sending permission.",
		"mailbox_default_receiving_enabled":   "Default mailbox receiving permission.",
		"mailbox_default_imap_enabled":        "Default mailbox IMAP permission.",
		"mailbox_default_pop3_enabled":        "Default mailbox POP3 permission.",
		"mailbox_default_managesieve_enabled": "Default mailbox ManageSieve permission.",
	} {
		attributes[name] = schema.BoolAttribute{Description: description, Optional: true, Computed: true}
	}
	for name, description := range map[string]string{
		"mailbox_default_incoming_limit": "Default mailbox incoming limit.",
		"mailbox_default_outgoing_limit": "Default mailbox outgoing limit.",
		"mailbox_default_storage_limit":  "Default mailbox storage limit.",
	} {
		attributes[name] = schema.Int64Attribute{Description: description, Optional: true, Computed: true}
	}
	for name, description := range map[string]string{
		"tags": "Domain tags.", "sender_denylist": "Denied senders.", "sender_allowlist": "Allowed senders.",
		"recipient_denylist": "Denied recipients.", "catchall_destinations": "Catchall destinations.",
	} {
		attributes[name] = schema.ListAttribute{Description: description, Optional: true, Computed: true, ElementType: types.StringType}
	}
	response.Schema = schema.Schema{
		Description: "Manages a Migadu domain. Migadu does not support deleting domains through its API; delete the domain in the Migadu admin UI before destroying this resource.",
		Attributes:  attributes,
	}
}

func (r *DomainResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if request.ProviderData == nil {
		return
	}
	if c, ok := request.ProviderData.(*client.MigaduClient); ok {
		r.MigaduClient = c
	} else {
		response.Diagnostics.AddError("Unexpected Resource Configure Type", fmt.Sprintf("Expected *client.MigaduClient, got: %T.", request.ProviderData))
	}
}

func domainList(ctx context.Context, value types.List, diags *diag.Diagnostics) *[]string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	var result []string
	diags.Append(value.ElementsAs(ctx, &result, false)...)
	if result == nil {
		result = []string{}
	}
	return &result
}

func domainString(value types.String) *string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	return value.ValueStringPointer()
}

func domainBool(value types.Bool) *bool {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	return value.ValueBoolPointer()
}

func domainInt64(value types.Int64) *int64 {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	return value.ValueInt64Pointer()
}

func (data *DomainResourceModel) payload(ctx context.Context, create bool, diags *diag.Diagnostics) *model.Domain {
	domain := &model.Domain{
		Description: domainString(data.Description), Tags: domainList(ctx, data.Tags, diags),
		MXProxyEnabled: domainBool(data.MXProxyEnabled), SpamAggressiveness: domainString(data.SpamAggressiveness),
		GreylistingEnabled: domainBool(data.GreylistingEnabled), SubjectRewritingEnabled: domainBool(data.SubjectRewritingEnabled),
		JunkSubjectKeywordSpam: domainBool(data.JunkSubjectKeywordSpam),
		SenderDenylist:         domainList(ctx, data.SenderDenylist, diags), SenderAllowlist: domainList(ctx, data.SenderAllowlist, diags),
		RecipientDenylist: domainList(ctx, data.RecipientDenylist, diags), CatchallDestinations: domainList(ctx, data.CatchallDestinations, diags),
		HostedDNS:                        domainBool(data.HostedDNS),
		MailboxDefaultIncomingLimit:      domainInt64(data.MailboxDefaultIncomingLimit),
		MailboxDefaultOutgoingLimit:      domainInt64(data.MailboxDefaultOutgoingLimit),
		MailboxDefaultStorageLimit:       domainInt64(data.MailboxDefaultStorageLimit),
		MailboxDefaultSendingEnabled:     domainBool(data.MailboxDefaultSendingEnabled),
		MailboxDefaultReceivingEnabled:   domainBool(data.MailboxDefaultReceivingEnabled),
		MailboxDefaultIMAPEnabled:        domainBool(data.MailboxDefaultIMAPEnabled),
		MailboxDefaultPOP3Enabled:        domainBool(data.MailboxDefaultPOP3Enabled),
		MailboxDefaultManageSieveEnabled: domainBool(data.MailboxDefaultManageSieveEnabled),
	}
	if create {
		domain.Name = data.Name.ValueString()
		domain.CreateDefaultAddresses = domainBool(data.CreateDefaultAddresses)
	}
	return domain
}

func (data *DomainResourceModel) setDomain(ctx context.Context, domain *model.Domain, diags *diag.Diagnostics) {
	data.State = types.StringPointerValue(domain.State)
	data.ActivatedAt = types.StringPointerValue(domain.ActivatedAt)
	data.DeactivatedAt = types.StringPointerValue(domain.DeactivatedAt)
	data.Description = types.StringPointerValue(domain.Description)
	data.SpamAggressiveness = types.StringPointerValue(domain.SpamAggressiveness)
	data.CanSend = types.BoolPointerValue(domain.CanSend)
	data.CanReceive = types.BoolPointerValue(domain.CanReceive)
	data.CanAccess = types.BoolPointerValue(domain.CanAccess)
	data.MXProxyEnabled = types.BoolPointerValue(domain.MXProxyEnabled)
	data.GreylistingEnabled = types.BoolPointerValue(domain.GreylistingEnabled)
	data.SubjectRewritingEnabled = types.BoolPointerValue(domain.SubjectRewritingEnabled)
	data.JunkSubjectKeywordSpam = types.BoolPointerValue(domain.JunkSubjectKeywordSpam)
	data.HostedDNS = types.BoolPointerValue(domain.HostedDNS)
	data.MailboxDefaultIncomingLimit = types.Int64PointerValue(domain.MailboxDefaultIncomingLimit)
	data.MailboxDefaultOutgoingLimit = types.Int64PointerValue(domain.MailboxDefaultOutgoingLimit)
	data.MailboxDefaultStorageLimit = types.Int64PointerValue(domain.MailboxDefaultStorageLimit)
	data.MailboxDefaultSendingEnabled = types.BoolPointerValue(domain.MailboxDefaultSendingEnabled)
	data.MailboxDefaultReceivingEnabled = types.BoolPointerValue(domain.MailboxDefaultReceivingEnabled)
	data.MailboxDefaultIMAPEnabled = types.BoolPointerValue(domain.MailboxDefaultIMAPEnabled)
	data.MailboxDefaultPOP3Enabled = types.BoolPointerValue(domain.MailboxDefaultPOP3Enabled)
	data.MailboxDefaultManageSieveEnabled = types.BoolPointerValue(domain.MailboxDefaultManageSieveEnabled)
	for _, entry := range []struct {
		target *types.List
		value  *[]string
	}{
		{&data.Tags, domain.Tags}, {&data.SenderDenylist, domain.SenderDenylist},
		{&data.SenderAllowlist, domain.SenderAllowlist}, {&data.RecipientDenylist, domain.RecipientDenylist},
		{&data.CatchallDestinations, domain.CatchallDestinations},
	} {
		if entry.value == nil {
			*entry.target = types.ListNull(types.StringType)
		} else {
			value, diagnostics := types.ListValueFrom(ctx, types.StringType, *entry.value)
			diags.Append(diagnostics...)
			*entry.target = value
		}
	}
}

func (r *DomainResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	var data DomainResourceModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}
	payload := data.payload(ctx, true, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}
	domain, err := r.MigaduClient.CreateDomain(ctx, payload)
	if err != nil {
		response.Diagnostics.AddError("Error Creating Domain", standardAPIErrorDetail(err))
		return
	}
	data.setDomain(ctx, domain, &response.Diagnostics)
	if !response.Diagnostics.HasError() {
		response.Diagnostics.Append(response.State.Set(ctx, &data)...)
	}
}

func (r *DomainResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	var data DomainResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}
	domain, err := r.MigaduClient.GetDomain(ctx, data.Name.ValueString())
	if isNotFound(err) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Error Reading Domain", standardAPIErrorDetail(err))
		return
	}
	data.setDomain(ctx, domain, &response.Diagnostics)
	if !response.Diagnostics.HasError() {
		response.Diagnostics.Append(response.State.Set(ctx, &data)...)
	}
}

func (r *DomainResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	var data DomainResourceModel
	response.Diagnostics.Append(request.Plan.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}
	payload := data.payload(ctx, false, &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}
	domain, err := r.MigaduClient.UpdateDomain(ctx, data.Name.ValueString(), payload)
	if err != nil {
		response.Diagnostics.AddError("Error Updating Domain", standardAPIErrorDetail(err))
		return
	}
	data.setDomain(ctx, domain, &response.Diagnostics)
	if !response.Diagnostics.HasError() {
		response.Diagnostics.Append(response.State.Set(ctx, &data)...)
	}
}

func (r *DomainResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	var data DomainResourceModel
	response.Diagnostics.Append(request.State.Get(ctx, &data)...)
	if response.Diagnostics.HasError() {
		return
	}
	_, err := r.MigaduClient.GetDomain(ctx, data.Name.ValueString())
	if isNotFound(err) {
		return
	}
	if err != nil {
		response.Diagnostics.AddError("Error Reading Domain", standardAPIErrorDetail(err))
		return
	}
	response.Diagnostics.AddError("Domain Deletion Not Supported", "Migadu does not support deleting domains through its API. Delete the domain in the Migadu admin UI, then retry.")
}

func (r *DomainResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("name"), request, response)
}
