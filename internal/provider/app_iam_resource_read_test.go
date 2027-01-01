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

func TestAppIAMReadFindsGrantWhenEmailCaseDiffers(t *testing.T) {
	ctx := context.Background()
	f := &fakePlayAPI{existing: []string{"CAN_VIEW_APP_QUALITY"}}
	r := &AppIAMResource{client: newFakeClient(t, f)}

	schemaResp := resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)

	recorded := types.SetValueMust(types.StringType, []attr.Value{types.StringValue("CAN_VIEW_FINANCIAL_DATA")})
	state := tfsdk.State{
		Schema: schemaResp.Schema,
		Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
	}
	require.False(t, state.Set(ctx, &appIAMResourceModel{
		UserID:              types.StringValue("User@Example.com"),
		AppID:               types.StringValue("app1"),
		Permissions:         recorded,
		ExpandedPermissions: recorded,
		PackageName:         types.StringNull(),
	}).HasError())

	resp := resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, &resp)
	require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
	require.False(t, resp.State.Raw.IsNull())

	var data appIAMResourceModel
	require.False(t, resp.State.Get(ctx, &data).HasError())
	assert.Equal(t, "User@Example.com", data.UserID.ValueString())
	assert.Equal(t,
		types.SetValueMust(types.StringType, []attr.Value{types.StringValue("CAN_VIEW_APP_QUALITY")}),
		data.ExpandedPermissions,
	)
	assert.Equal(t, 0, f.patchCalls)
}
