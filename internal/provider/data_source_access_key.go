package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/madacluster/netmaker-terraform-provider/helper"
)

func AddIdAccessKeySchema() map[string]*schema.Schema {
	result := helper.CreateAccessKeySchema()
	result["id"] = &schema.Schema{
		Type:     schema.TypeString,
		Required: true,
	}
	return result
}

func dataSourceAccessKey() *schema.Resource {
	return &schema.Resource{
		// This description is used by the documentation generator and the language server.
		Description: "AccessKey Data source in the Terraform provider Netmaker.",

		ReadContext: dataSourceAccessKeyRead,

		Schema: helper.CreateAccessKeySchema(),
	}
}

func dataSourceAccessKeyRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	// use the meta value to retrieve your client from the provider configure method
	client := meta.(*helper.Client)
	accessKeyID := d.Get("name").(string)
	netID := d.Get("netid").(string)

	// Warning or errors can be collected in a slice type
	var diags diag.Diagnostics

	key, err := client.GetKey(netID, accessKeyID)
	if err != nil {
		return diag.FromErr(err)
	}
	if key == nil {
		return diag.Errorf("access key %q not found in network %q", accessKeyID, netID)
	}
	err = helper.SetAccessKeySchemaData(d, key, netID)

	if err != nil {
		return diag.FromErr(err)
	}

	return diags
}
