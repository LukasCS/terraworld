package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/LukasCS/terraworld/internal/world"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type castleResource struct{ store *world.Store }

type castleModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	X           types.Int64  `tfsdk:"x"`
	Z           types.Int64  `tfsdk:"z"`
	Width       types.Int64  `tfsdk:"width"`
	Depth       types.Int64  `tfsdk:"depth"`
	WallHeight  types.Int64  `tfsdk:"wall_height"`
	TowerHeight types.Int64  `tfsdk:"tower_height"`
	KeepHeight  types.Int64  `tfsdk:"keep_height"`
	Gate        types.Bool   `tfsdk:"gate"`
	Material    types.String `tfsdk:"material"`
	BlockCount  types.Int64  `tfsdk:"block_count"`
	TopView     types.String `tfsdk:"top_view"`
	SideView    types.String `tfsdk:"side_view"`
	Change      types.String `tfsdk:"change"`
}

var (
	_ resource.ResourceWithModifyPlan     = (*castleResource)(nil)
	_ resource.ResourceWithValidateConfig = (*castleResource)(nil)
	_ resource.ResourceWithImportState    = (*castleResource)(nil)
	_ resource.ResourceWithConfigure      = (*castleResource)(nil)
)

func newCastle() resource.Resource { return &castleResource{} }

const editedOutside = "the castle file was edited outside Terraform"

func (r *castleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_castle"
}

func (r *castleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A voxel castle: walls with battlements, optional corner towers, a gate and a central keep.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true, Description: "Same as name.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"name": schema.StringAttribute{Required: true, Description: "Unique name; also the file name. Changing it rebuilds the castle.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"x": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0), Description: "West edge, in blocks."},
			"z": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0), Description: "North edge, in blocks."},
			"width": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(15),
				Description: fmt.Sprintf("East-west size, %d to %d.", world.MinSize, world.MaxSize)},
			"depth": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(11),
				Description: fmt.Sprintf("North-south size, %d to %d.", world.MinSize, world.MaxSize)},
			"wall_height": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(4),
				Description: fmt.Sprintf("Wall height without battlements, 2 to %d.", world.MaxWall)},
			"tower_height": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(7),
				Description: "Corner tower height; 0 for no towers. Must be above wall_height."},
			"keep_height": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0),
				Description: "Central keep height; 0 for no keep."},
			"gate": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true),
				Description: "Opening in the middle of the south wall."},
			"material": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("stone"),
				Description: "One of: " + strings.Join(world.Materials, ", ") + "."},
			"block_count": schema.Int64Attribute{Computed: true, Description: "Number of blocks; known at plan time."},
			"top_view": schema.StringAttribute{Computed: true,
				Description: "The castle seen from above (# wall, T tower, K keep, = gate). Known at plan time, so terraform plan shows the change line by line."},
			"side_view": schema.StringAttribute{Computed: true,
				Description: "The castle seen from the south (# front wall, + further back, ^ keep roof, F flag). Known at plan time."},
			"change": schema.StringAttribute{Computed: true, Description: "Blocks added, removed and changed by the last plan."},
		},
	}
}

func (r *castleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	s, ok := req.ProviderData.(*world.Store)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	r.store = s
}

func toCastle(m castleModel) world.Castle {
	return world.Castle{
		Name: m.Name.ValueString(), X: int(m.X.ValueInt64()), Z: int(m.Z.ValueInt64()),
		Width: int(m.Width.ValueInt64()), Depth: int(m.Depth.ValueInt64()),
		WallHeight: int(m.WallHeight.ValueInt64()), TowerHeight: int(m.TowerHeight.ValueInt64()),
		KeepHeight: int(m.KeepHeight.ValueInt64()), Gate: m.Gate.ValueBool(), Material: m.Material.ValueString(),
	}
}

func fromCastle(c world.Castle, blockCount int, change string) castleModel {
	return castleModel{
		ID: types.StringValue(c.Name), Name: types.StringValue(c.Name),
		X: types.Int64Value(int64(c.X)), Z: types.Int64Value(int64(c.Z)),
		Width: types.Int64Value(int64(c.Width)), Depth: types.Int64Value(int64(c.Depth)),
		WallHeight: types.Int64Value(int64(c.WallHeight)), TowerHeight: types.Int64Value(int64(c.TowerHeight)),
		KeepHeight: types.Int64Value(int64(c.KeepHeight)), Gate: types.BoolValue(c.Gate),
		Material: types.StringValue(c.Material), BlockCount: types.Int64Value(int64(blockCount)),
		TopView: types.StringValue(c.TopView()), SideView: types.StringValue(c.SideView()),
		Change: types.StringValue(change),
	}
}

func (r *castleResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var m castleModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Only check what is known now; unknown values are checked again in ModifyPlan.
	for _, v := range []types.Int64{m.X, m.Z, m.Width, m.Depth, m.WallHeight, m.TowerHeight, m.KeepHeight} {
		if v.IsUnknown() {
			return
		}
	}
	if m.Name.IsUnknown() || m.Material.IsUnknown() || m.Gate.IsUnknown() {
		return
	}
	c := toCastle(withDefaults(m))
	for _, problem := range c.Validate() {
		resp.Diagnostics.AddAttributeError(path.Root(attrOf(problem)), "Invalid castle", problem)
	}
}

// withDefaults fills unset attributes the same way the schema defaults do.
func withDefaults(m castleModel) castleModel {
	def := func(v types.Int64, d int64) types.Int64 {
		if v.IsNull() {
			return types.Int64Value(d)
		}
		return v
	}
	m.X, m.Z = def(m.X, 0), def(m.Z, 0)
	m.Width, m.Depth = def(m.Width, 15), def(m.Depth, 11)
	m.WallHeight, m.TowerHeight, m.KeepHeight = def(m.WallHeight, 4), def(m.TowerHeight, 7), def(m.KeepHeight, 0)
	if m.Gate.IsNull() {
		m.Gate = types.BoolValue(true)
	}
	if m.Material.IsNull() {
		m.Material = types.StringValue("stone")
	}
	return m
}

func attrOf(problem string) string {
	if i := strings.Index(problem, " "); i > 0 {
		return problem[:i]
	}
	return "name"
}

func (r *castleResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return // destroy
	}
	var plan castleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	for _, v := range []types.Int64{plan.X, plan.Z, plan.Width, plan.Depth, plan.WallHeight, plan.TowerHeight, plan.KeepHeight} {
		if v.IsUnknown() {
			return // computed values stay "known after apply"
		}
	}
	if plan.Name.IsUnknown() || plan.Material.IsUnknown() || plan.Gate.IsUnknown() {
		return
	}
	c := toCastle(plan)
	if problems := c.Validate(); len(problems) > 0 {
		for _, p := range problems {
			resp.Diagnostics.AddAttributeError(path.Root(attrOf(p)), "Invalid castle", p)
		}
		return
	}
	after := c.Blocks()
	change := world.Summary(nil, after)
	if !req.State.Raw.IsNull() {
		var state castleModel
		resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if state.Name.ValueString() == c.Name {
			before := toCastle(state).Blocks()
			if state.Change.ValueString() == editedOutside {
				change = "rewrite the castle file to match the config"
			} else if a, rm, ch := world.Diff(before, after); a+rm+ch == 0 {
				change = state.Change.ValueString() // nothing to do: keep the stored text so there is no diff
			} else {
				change = world.Summary(before, after)
			}
		}
	}
	plan.ID = types.StringValue(c.Name)
	plan.BlockCount = types.Int64Value(int64(len(after)))
	plan.TopView = types.StringValue(c.TopView())
	plan.SideView = types.StringValue(c.SideView())
	plan.Change = types.StringValue(change)
	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func (r *castleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan castleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c := toCastle(plan)
	if _, _, found, err := r.store.Load(c.Name); err == nil && found {
		resp.Diagnostics.AddError("Castle already exists",
			fmt.Sprintf("A castle named %q is already in %s. Import it or pick another name.", c.Name, r.store.Dir))
		return
	}
	if err := r.store.Save(c); err != nil {
		resp.Diagnostics.AddError("Could not write the castle", err.Error())
		return
	}
	m := fromCastle(c, len(c.Blocks()), plan.Change.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *castleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state castleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, blocks, found, err := r.store.Load(state.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Could not read the castle", err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx) // the file was deleted outside Terraform: plan will rebuild it
		return
	}
	// The file is the truth: if someone edited it, the plan shows the way back to the config.
	change := state.Change.ValueString()
	if a, rm, ch := world.Diff(c.Blocks(), blocks); a+rm+ch != 0 {
		change = editedOutside
	}
	m := fromCastle(c, len(blocks), change)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *castleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan castleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c := toCastle(plan)
	if err := r.store.Save(c); err != nil {
		resp.Diagnostics.AddError("Could not write the castle", err.Error())
		return
	}
	m := fromCastle(c, len(c.Blocks()), plan.Change.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *castleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state castleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.store.Delete(state.Name.ValueString()); err != nil {
		resp.Diagnostics.AddError("Could not delete the castle", err.Error())
	}
}

func (r *castleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	c, blocks, found, err := r.store.Load(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Could not read the castle", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("No such castle", fmt.Sprintf("There is no castle file for %q in %s.", req.ID, r.store.Dir))
		return
	}
	m := fromCastle(c, len(blocks), "imported")
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
