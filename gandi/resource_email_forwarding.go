package gandi

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	gandiemail "github.com/go-gandi/go-gandi/email"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func resourceEmailForwarding() *schema.Resource {
	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"source": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Account alias name",
			},
			"destinations": {
				Type:        schema.TypeList,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Required:    true,
				Description: "Forwards to email addresses",
			},
		},
		CreateContext: resourceEmailForwardingCreate,
		DeleteContext: resourceEmailForwardingDelete,
		ReadContext:   resourceEmailForwardingRead,
		UpdateContext: resourceEmailForwardingUpdate,
		Importer: &schema.ResourceImporter{
			StateContext: resourceEmailForwardingImport,
		},
	}
}

func splitID(id string) (source, domain string, err error) {
	parts := strings.SplitN(id, "@", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid id %q: expected source@domain", id)
	}
	return parts[0], parts[1], nil
}

func resourceEmailForwardingCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*clients).Email
	source := d.Get("source").(string)
	email, domain, err := splitID(source)
	if err != nil {
		return diag.FromErr(err)
	}

	var destinations []string
	for _, i := range d.Get("destinations").([]interface{}) {
		destinations = append(destinations, i.(string))
	}
	sort.Strings(destinations)

	request := gandiemail.CreateForwardRequest{
		Source:       email,
		Destinations: destinations,
	}

	if err := client.CreateForward(domain, request); err != nil {
		return diag.FromErr(err)
	}

	d.SetId(email + "@" + domain)

	return resourceEmailForwardingRead(ctx, d, meta)
}

func resourceEmailForwardingRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*clients).Email
	source, domain, err := splitID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	response, err := getEmailForwarding(domain, source, client)
	if err != nil {
		if isNotFound(err) || errors.Is(err, errEmailForwardingNotFound) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	if err = d.Set("source", d.Id()); err != nil {
		return diag.FromErr(fmt.Errorf("failed to set source for %s: %s", d.Id(), err))
	}
	if err = d.Set("destinations", response.Destinations); err != nil {
		return diag.FromErr(fmt.Errorf("failed to set destination for %s: %s", d.Id(), err))
	}
	return nil
}

func resourceEmailForwardingUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*clients).Email
	source, domain, err := splitID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	var destinations []string
	for _, i := range d.Get("destinations").([]interface{}) {
		destinations = append(destinations, i.(string))
	}

	request := gandiemail.UpdateForwardRequest{
		Destinations: destinations,
	}

	if err := client.UpdateForward(domain, source, request); err != nil {
		return diag.FromErr(err)
	}
	return resourceEmailForwardingRead(ctx, d, meta)
}

func resourceEmailForwardingDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	client := meta.(*clients).Email
	source, domain, err := splitID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	if err := client.DeleteForward(domain, source); err != nil {
		if isNotFound(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}
	d.SetId("")
	return nil
}

func resourceEmailForwardingImport(ctx context.Context, d *schema.ResourceData, meta interface{}) ([]*schema.ResourceData, error) {
	client := meta.(*clients).Email
	source, domain, err := splitID(d.Id())
	if err != nil {
		return nil, err
	}

	response, err := getEmailForwarding(domain, source, client)
	if err != nil {
		return nil, err
	}

	if err = d.Set("destinations", response.Destinations); err != nil {
		return nil, fmt.Errorf("failed to set destinations for %s: %s", d.Id(), err)
	}

	return []*schema.ResourceData{d}, nil
}

var errEmailForwardingNotFound = errors.New("email forwarding not found")

func getEmailForwarding(domain string, source string, client *gandiemail.Email) (gandiemail.GetForwardRequest, error) {
	parameters := gandiemail.GetForwardQueryParameters{
		Source: source,
	}

	forwards, err := client.GetForwardsWithQueryParameters(domain, parameters)
	if err != nil {
		return gandiemail.GetForwardRequest{}, err
	}

	for _, found := range forwards {
		if found.Source == source {
			sort.Strings(found.Destinations)
			return found, nil
		}
	}

	return gandiemail.GetForwardRequest{}, fmt.Errorf("%w: %s@%s", errEmailForwardingNotFound, source, domain)
}
