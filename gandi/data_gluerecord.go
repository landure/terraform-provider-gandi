package gandi

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceGlueRecord() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"zone": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Domain name",
			},
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Host name of the glue record",
			},
			"ips": {
				Type:        schema.TypeList,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Computed:    true,
				Description: "A list of the ip addresses provided for the glue record",
			},
		},
		ReadContext: dataSourceGlueRecordRead,
	}
}

func dataSourceGlueRecordRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*clients).Domain
	zone := d.Get("zone").(string)
	name := d.Get("name").(string)
	found, err := client.GetGlueRecord(zone, name)
	if err != nil {
		if isNotFound(err) {
			return diag.Errorf("glue record %q not found in zone %q", name, zone)
		}
		return diag.FromErr(fmt.Errorf("failed to retrieve glue record '%s' in zone '%s': %w", name, zone, err))
	}
	d.SetId(found.Name)
	if err = d.Set("ips", found.IPs); err != nil {
		return diag.FromErr(fmt.Errorf("failed to set ips for %s: %w", d.Id(), err))
	}
	return nil
}
