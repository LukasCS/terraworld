// Package provider is the Terraform side of TerraWorld.
package provider

import (
	"context"
	"os"

	"github.com/LukasCS/terraworld/internal/world"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type terraWorld struct{ version string }

type providerModel struct {
	OutputDir types.String `tfsdk:"output_dir"`
}

// New returns the provider factory used by main and by the tests.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &terraWorld{version: version} }
}

func (p *terraWorld) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "world"
	resp.Version = p.version
}

func (p *terraWorld) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Builds a voxel world on disk. Each resource is a structure; apply writes world.json and world.html.",
		Attributes: map[string]schema.Attribute{
			"output_dir": schema.StringAttribute{
				Optional:    true,
				Description: "Folder for the world files. Defaults to the TERRAWORLD_DIR environment variable, or ./world.",
			},
		},
	}
}

func (p *terraWorld) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var m providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	dir := "world"
	if env := os.Getenv("TERRAWORLD_DIR"); env != "" {
		dir = env
	}
	if !m.OutputDir.IsNull() && !m.OutputDir.IsUnknown() && m.OutputDir.ValueString() != "" {
		dir = m.OutputDir.ValueString()
	}
	store := &world.Store{Dir: dir}
	resp.ResourceData = store
	resp.DataSourceData = store
}

func (p *terraWorld) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{newCastle}
}

func (p *terraWorld) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}
