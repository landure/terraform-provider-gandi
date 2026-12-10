package gandi

import (
	"context"
	"fmt"
	"time"

	"github.com/go-gandi/go-gandi/certificate"
	"github.com/go-gandi/go-gandi/simplehosting"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceSimpleHostingVhost() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceSimpleHostingVhostCreate,
		ReadContext:   resourceSimpleHostingVhostRead,
		DeleteContext: resourceSimpleHostingVhostDelete,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: map[string]*schema.Schema{
			"instance_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The ID of the SimpleHosting instance",
				ForceNew:    true,
			},
			"fqdn": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The FQDN of the Vhost",
				ForceNew:    true,
			},
			"linked_dns_zone_alteration": {
				Type:        schema.TypeBool,
				Description: "Whether to alter the linked DNS Zone",
				ForceNew:    true,
				Optional:    true,
				Default:     true,
			},
			"certificate_id": {
				Type:        schema.TypeString,
				Computed:    true,
				Description: "The ID of the created free certificate",
			},
			"application": {
				Type:        schema.TypeString,
				Description: "The name of an application to install ('grav', 'matomo', 'nextcloud', 'prestashop', 'wordpress')",
				ForceNew:    true,
				Optional:    true,
			},
		},
		Timeouts: &schema.ResourceTimeout{Default: schema.DefaultTimeout(5 * time.Minute)},
	}
}

// freeCertificateCreate creates a free certificate for the Vhost.
func freeCertificateCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*clients).Certificate
	response, err := client.CreateCertificate(
		certificate.CreateCertificateRequest{
			CN:      d.Get("fqdn").(string),
			Package: "cert_free_1_0_0",
		},
	)
	if err != nil {
		return err
	}
	certificateId := response.ID
	err = d.Set("certificate_id", certificateId)
	if err != nil {
		return err
	}
	return nil
}

func freeCertificateDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(*clients).Certificate
	certificateId := d.Get("certificate_id").(string)
	if certificateId == "" {
		return nil
	}
	_, err := client.DeleteCertificate(certificateId)
	return err
}

func resourceSimpleHostingVhostCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*clients).SimpleHosting
	instanceId := d.Get("instance_id").(string)
	fqdn := d.Get("fqdn").(string)
	request := simplehosting.CreateVhostRequest{
		FQDN: fqdn,
	}
	if d.Get("linked_dns_zone_alteration").(bool) {
		request.LinkedDNSZone = &simplehosting.LinkedDNSZoneRequest{
			AllowAlteration:        true,
			AlowAlterationOverride: true,
		}
	}
	_, err := client.CreateVhost(
		instanceId,
		request,
	)
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(fqdn)

	err = resource.RetryContext(ctx, d.Timeout(schema.TimeoutCreate), func() *resource.RetryError {
		instance, err := client.GetVhost(instanceId, fqdn)
		if err != nil {
			return resource.RetryableError(fmt.Errorf("error getting vhost %s of instance %s: %s", fqdn, instanceId, err))
		}
		if instance.Status != "active" {
			return resource.RetryableError(fmt.Errorf("expected vhost %s of instance %s to be active but was in state %s", fqdn, instanceId, instance.Status))
		}
		return nil
	})
	if err != nil {
		return diag.FromErr(err)
	}

	// Note it is plan to let the SimpleHosting API manage the
	// certificate. For now, we have to create in the Terraform
	// provider.
	err = freeCertificateCreate(d, meta)
	if err != nil {
		return diag.FromErr(err)
	}

	// Unfortunately, it is not possible to set an Application on
	// the Vhost creation: we then have to update the vhost once
	// created:/
	applicationName := d.Get("application").(string)
	if applicationName != "" {
		_, err = client.UpdateVhost(
			instanceId,
			fqdn,
			simplehosting.PatchVhostRequest{
				Application: &simplehosting.Application{
					Name: applicationName,
				},
			},
		)
		if err != nil {
			return diag.FromErr(err)
		}
	}
	return resourceSimpleHostingVhostRead(ctx, d, meta)
}

func resourceSimpleHostingVhostRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*clients).SimpleHosting
	instanceId := d.Get("instance_id").(string)
	fqdn := d.Get("fqdn").(string)
	found, err := client.GetVhost(instanceId, fqdn)
	if err != nil {
		if isNotFound(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(fmt.Errorf("unknown simplehosting vhost '%s' of instance '%s': %w", instanceId, fqdn, err))
	}

	d.SetId(found.FQDN)
	if err = d.Set("linked_dns_zone_alteration", found.LinkedDNSZone.AllowAlteration); err != nil {
		return diag.FromErr(fmt.Errorf("failed to set linked_dns_zone_alteration for %s: %w", d.Id(), err))
	}
	if found.Application != nil {
		if err = d.Set("application", found.Application.Name); err != nil {
			return diag.FromErr(fmt.Errorf("failed to set application for %s: %w", d.Id(), err))
		}
	}
	if err = d.Set("certificate_id", d.Get("certificate_id").(string)); err != nil {
		return diag.FromErr(fmt.Errorf("failed to set certificate_id for %s: %w", d.Id(), err))
	}
	return nil
}

func resourceSimpleHostingVhostDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*clients).SimpleHosting
	instanceId := d.Get("instance_id").(string)
	fqdn := d.Get("fqdn").(string)
	_, err := client.DeleteVhost(instanceId, fqdn)
	if err != nil {
		if isNotFound(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	// Note it is planned to let the SimpleHosting API manage the
	// certificate. For now, we try to delete it but do not block
	// vhost deletion on certificate cleanup errors.
	var diags diag.Diagnostics
	if err := freeCertificateDelete(d, meta); err != nil {
		diags = append(diags, diag.Diagnostic{
			Severity: diag.Warning,
			Summary:  "Failed to delete free certificate",
			Detail:   fmt.Sprintf("%s (certificate_id may be unknown after import/refresh)", err.Error()),
		})
	}

	err = resource.RetryContext(ctx, d.Timeout(schema.TimeoutDelete), func() *resource.RetryError {
		_, err := client.GetVhost(instanceId, fqdn)
		if err != nil {
			if isNotFound(err) {
				return nil
			}
			return resource.RetryableError(fmt.Errorf("error checking deletion of vhost %s on instance %s: %s", fqdn, instanceId, err))
		}
		return resource.RetryableError(fmt.Errorf("vhost %s of instance %s has not been deleted yet", fqdn, instanceId))
	})
	if err != nil {
		diags = append(diags, diag.FromErr(err)...)
	}
	return diags
}
