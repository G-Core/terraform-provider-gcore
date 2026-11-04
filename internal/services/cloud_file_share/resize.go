package cloud_file_share

import (
	"context"
	"io"
	"net/http"

	"github.com/G-Core/gcore-go/cloud"
	"github.com/G-Core/gcore-go/option"
	"github.com/G-Core/gcore-go/packages/param"
	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/G-Core/terraform-provider-gcore/internal/apijson"
	"github.com/G-Core/terraform-provider-gcore/internal/custom"
	"github.com/G-Core/terraform-provider-gcore/internal/logging"
)

// resize changes the file share to the planned size and reads the computed
// attributes back into data.
func (r *CloudFileShareResource) resize(ctx context.Context, data *CloudFileShareModel) (diags diag.Diagnostics) {
	params := cloud.FileShareResizeParams{Size: data.Size.ValueInt64()}
	if !data.ProjectID.IsNull() {
		params.ProjectID = param.NewOpt(data.ProjectID.ValueInt64())
	}
	if !data.RegionID.IsNull() {
		params.RegionID = param.NewOpt(data.RegionID.ValueInt64())
	}
	res := new(http.Response)
	_, err := r.client.Cloud.FileShares.ResizeAndPoll(
		ctx,
		data.ID.ValueString(),
		params,
		option.WithResponseBodyInto(&res),
		option.WithMiddleware(logging.Middleware(ctx)),
	)
	if err != nil {
		diags.AddError("failed to make http request", err.Error())
		return diags
	}
	bytes, _ := io.ReadAll(res.Body)
	// Decode into the struct itself. Through a pointer to the local pointer,
	// the decoder may allocate a new struct that the caller never sees.
	err = apijson.UnmarshalComputed(bytes, data)
	if err != nil {
		diags.AddError("failed to deserialize http request", err.Error())
		return diags
	}
	if tags, ok := custom.ConvertAPITagsToCustomfieldMap(ctx, bytes); ok {
		data.Tags = tags
	}
	return diags
}
