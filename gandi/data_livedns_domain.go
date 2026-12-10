package gandi

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataSourceLiveDNSDomain() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceLiveDNSDomainRead,
		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The FQDN of the domain",
			},
		},
	}
}

func dataSourceLiveDNSDomainRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*clients).LiveDNS
	name := d.Get("name").(string)
	found, err := client.GetDomain(name)
	if err != nil {
		if isNotFound(err) {
			return diag.Errorf("livedns domain %q not found", name)
		}
		return diag.FromErr(fmt.Errorf("failed to retrieve livedns domain '%s': %w", name, err))
	}
	d.SetId(found.FQDN)
	if err = d.Set("name", found.FQDN); err != nil {
		return diag.FromErr(fmt.Errorf("failed to set name for %s: %w", d.Id(), err))
	}
	return nil
}
