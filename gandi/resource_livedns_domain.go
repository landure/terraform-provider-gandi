package gandi

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"time"

	"github.com/go-gandi/go-gandi/livedns"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceLiveDNSDomain() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceLiveDNSDomainCreate,
		ReadContext:   resourceLiveDNSDomainRead,
		UpdateContext: resourceLiveDNSDomainUpdate,
		DeleteContext: resourceLiveDNSDomainDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: map[string]*schema.Schema{
			"name": {
				Type:        schema.TypeString,
				Required:    true,
				ForceNew:    true,
				Description: "The FQDN of the domain",
			},
			"ttl": {
				Type:        schema.TypeInt,
				Optional:    true,
				ForceNew:    true,
				Description: "The SOA TTL for the domain",
				Deprecated:  "This ttl attribute will be removed on next major release: this attribute should not be exposed to the user.\nSee https://github.com/go-gandi/terraform-provider-gandi/pull/90 for details.",
			},
			"automatic_snapshots": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
				Description: "Enable or disable the automatic creation of snapshots when records are changed",
			},
		},
		Timeouts: &schema.ResourceTimeout{Default: schema.DefaultTimeout(1 * time.Minute)},
	}
}

func resourceLiveDNSDomainCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	soaTTL := 86400
	name := d.Get("name").(string)
	if ttl, ok := d.GetOk("ttl"); ok {
		soaTTL = ttl.(int)
	}
	client := meta.(*clients).LiveDNS
	_, err := client.CreateDomain(name, soaTTL)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(name)
	autosnap := d.Get("automatic_snapshots").(bool)
	if _, err := client.UpdateDomain(name, livedns.UpdateDomainRequest{AutomaticSnapshots: &autosnap}); err != nil {
		return diag.FromErr(fmt.Errorf("failed to enable automatic snapshots for %s: %w", name, err))
	}
	return resourceLiveDNSDomainRead(ctx, d, meta)
}

func resourceLiveDNSDomainRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*clients).LiveDNS
	zone, err := client.GetDomain(d.Id())
	if err != nil {
		if isNotFound(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}
	d.SetId(zone.FQDN)
	if err = d.Set("name", zone.FQDN); err != nil {
		return diag.FromErr(fmt.Errorf("failed to set name for %s: %w", d.Id(), err))
	}
	if err = d.Set("automatic_snapshots", zone.AutomaticSnapshots); err != nil {
		return diag.FromErr(fmt.Errorf("failed to set automatic_snapshots for %s: %w", d.Id(), err))
	}
	return nil
}

func resourceLiveDNSDomainUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*clients).LiveDNS
	name := d.Get("name").(string)

	if d.HasChange("automatic_snapshots") {
		a := d.Get("automatic_snapshots").(bool)
		if _, err := client.UpdateDomain(name, livedns.UpdateDomainRequest{AutomaticSnapshots: &a}); err != nil {
			return diag.FromErr(fmt.Errorf("failed to enable automatic snapshots for %s: %w", name, err))
		}
	}
	return resourceLiveDNSDomainRead(ctx, d, meta)
}

func resourceLiveDNSDomainDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	return diag.Errorf("deleting gandi_livedns_domain is not supported by this provider; remove it from state with `terraform state rm` if you no longer want to manage it")
}
