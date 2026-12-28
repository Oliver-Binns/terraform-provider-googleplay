package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readUser(t *testing.T, email string) resource.ReadResponse {
	ctx := context.Background()
	r := &UserResource{client: newFakeClient(t, &fakePlayAPI{})}

	schemaResp := resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)

	state := tfsdk.State{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}
	require.False(t, state.Set(ctx, &userResourceModel{
		ID:                  types.StringValue(email),
		Name:                types.StringValue(""),
		Email:               types.StringValue(email),
		GlobalPermissions:   types.SetValueMust(types.StringType, []attr.Value{types.StringValue("CAN_VIEW_FINANCIAL_DATA_GLOBAL")}),
		ExpandedPermissions: types.SetValueMust(types.StringType, []attr.Value{types.StringValue("CAN_VIEW_FINANCIAL_DATA_GLOBAL")}),
	}).HasError())

	resp := resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, &resp)
	require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
	return resp
}

func TestUserReadRemovesUserMissingFromAccount(t *testing.T) {
	resp := readUser(t, "removed@example.com")

	assert.True(t, resp.State.Raw.IsNull())
}

func TestUserReadKeepsUserPresentInAccount(t *testing.T) {
	resp := readUser(t, "user@example.com")

	assert.False(t, resp.State.Raw.IsNull())
}

func TestUserReadKeepsUserWhenEmailCaseDiffers(t *testing.T) {
	resp := readUser(t, "User@Example.com")

	require.False(t, resp.State.Raw.IsNull())

	var data userResourceModel
	require.False(t, resp.State.Get(context.Background(), &data).HasError())
	assert.Equal(t, "User@Example.com", data.Email.ValueString())
}
